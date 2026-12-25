package socks5

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sync"

	"github.com/we-apranik/apranik/module/proxy/socks5/wire"
	"github.com/we-apranik/apranik/shared/socksaddr"
	"github.com/we-apranik/apranik/shared/streamdeadline"
	"github.com/we-apranik/apranik/spec"
)

// associationClient is the client a SOCKS5 outbound uses for a UDP session:
// UDP ASSOCIATE on the control stream, then the datagrams on a socket core
// opens.
type associationClient struct {
	streamClient
	maxDatagramSize int

	socket spec.UDPAssociateSocketFunc
}

var _ spec.UDPAssociateClient = (*associationClient)(nil)

func (c *associationClient) SetAssociateSocket(socket spec.UDPAssociateSocketFunc) { c.socket = socket }

func (c *associationClient) RequestAssociation(ctx context.Context, controlStream spec.Stream, metadata spec.Metadata) (spec.Datagram, error) {
	if c.socket == nil {
		return nil, errors.New("socks5: core granted no socket for UDP ASSOCIATE")
	}

	ctx, cancel := context.WithTimeout(ctx, c.handshakeTimeout)
	defer cancel()
	defer streamdeadline.BindToContext(ctx, controlStream)()

	if err := c.negotiate(controlStream); err != nil {
		return nil, err
	}

	// RFC 1928 §7: the address the client will send from, all zero when it
	// does not know, which is always the case before the socket is opened.
	request := append([]byte{wire.Version5, wire.CommandUDPAssociate, 0x00}, socksaddr.AddressIPv4, 0, 0, 0, 0, 0, 0)
	if _, err := controlStream.Write(request); err != nil {
		return nil, fmt.Errorf("socks5: sending request: %w", err)
	}

	var reply [3]byte
	if _, err := io.ReadFull(controlStream, reply[:]); err != nil {
		return nil, fmt.Errorf("socks5: reading reply: %w", err)
	}
	if reply[0] != wire.Version5 {
		return nil, fmt.Errorf("socks5: reply version X'%02X', want X'05'", reply[0])
	}
	if reply[1] != wire.ReplySucceeded {
		return nil, &wire.ReplyError{Code: reply[1]}
	}
	relayDeclared, err := socksaddr.ReadAddress(controlStream)
	if err != nil {
		return nil, fmt.Errorf("socks5: reading the relay address: %w", err)
	}
	relay, err := reachableRelay(relayDeclared, controlStream.RemoteAddr())
	if err != nil {
		return nil, err
	}

	socket, err := c.socket(ctx)
	if err != nil {
		return nil, fmt.Errorf("socks5: opening a datagram socket: %w", err)
	}

	association := &clientAssociation{
		controlStream: controlStream,
		socket:        socket,
		relay:         relay,
		readBuffer:    make([]byte, c.maxDatagramSize+largestUDPHeader),
	}
	go association.closeWhenControlStreamEnds()
	return association, nil
}

// A proxy may name 0.0.0.0, or an address only it can reach: the address the
// control stream is connected to is the one this side knows works. A name is
// refused, because only the base transport resolves.
func reachableRelay(declared spec.Destination, controlRemote net.Addr) (spec.Destination, error) {
	declaredIP, isIP := declared.IP()
	if !isIP {
		return spec.Destination{}, fmt.Errorf("socks5: the relay address %s is a name, not an IP", declared)
	}
	if declared.Port() == 0 {
		return spec.Destination{}, errors.New("socks5: the relay address has port 0")
	}
	if !declaredIP.IsUnspecified() {
		return declared, nil
	}

	controlEndpoint := spec.NewEndpointFromNetAddr(controlRemote)
	if !controlEndpoint.IsValid() {
		return spec.Destination{}, errors.New("socks5: the relay address is unspecified and the control stream's address is not an IP and port")
	}
	return spec.NewDestinationFromIP(controlEndpoint.Addr().Unmap(), declared.Port())
}

// clientAssociation puts the RFC 1928 UDP request header on each datagram sent
// to the proxy's relay and takes it off each one that comes back: below it
// addresses are the relay's, above it they are the real destinations.
//
// Safe for one reader and many writers, which is what a session needs.
type clientAssociation struct {
	controlStream spec.Stream
	socket        spec.Datagram
	relay         spec.Destination
	readBuffer    []byte

	writeBufferMutex sync.Mutex
	writeBuffer      []byte

	closeOnce sync.Once
	closeErr  error
}

func (a *clientAssociation) ReadFrom(payload []byte) (int, spec.Destination, error) {
	for {
		size, sender, err := a.socket.ReadFrom(a.readBuffer)
		if err != nil {
			return 0, spec.Destination{}, err
		}
		if !sameEndpoint(sender, a.relay) {
			continue
		}

		datagram := a.readBuffer[:size]
		if len(datagram) <= len(wire.UDPHeaderStart) || !bytes.HasPrefix(datagram, wire.UDPHeaderStart[:]) {
			// Wrong reserved bytes, or a fragment: reassembly is optional in
			// RFC 1928 and this client refuses it, as the server does.
			continue
		}

		source, addressLength, err := socksaddr.ParseAddress(datagram[len(wire.UDPHeaderStart):])
		if err != nil {
			continue
		}

		message := datagram[len(wire.UDPHeaderStart)+addressLength:]
		if len(message) > len(payload) {
			return 0, source, fmt.Errorf("socks5: %d byte payload into a %d byte buffer: %w", len(message), len(payload), spec.ErrMessageTooLong)
		}
		return copy(payload, message), source, nil
	}
}

func (a *clientAssociation) WriteTo(payload []byte, destination spec.Destination) (int, error) {
	a.writeBufferMutex.Lock()
	defer a.writeBufferMutex.Unlock()

	request, err := socksaddr.AppendAddress(append(a.writeBuffer[:0], wire.UDPHeaderStart[:]...), destination)
	if err != nil {
		return 0, err
	}
	request = append(request, payload...)
	a.writeBuffer = request

	if _, err := a.socket.WriteTo(request, a.relay); err != nil {
		return 0, err
	}
	return len(payload), nil
}

func (a *clientAssociation) Close() error {
	a.closeOnce.Do(func() {
		controlErr := a.controlStream.Close()
		socketErr := a.socket.Close()
		a.closeErr = errors.Join(controlErr, socketErr)
	})
	return a.closeErr
}

func (a *clientAssociation) LocalAddr() net.Addr { return a.socket.LocalAddr() }

// The proxy ends the association by closing the control stream, so a read that
// ends it ends the datagrams too.
func (a *clientAssociation) closeWhenControlStreamEnds() {
	io.Copy(io.Discard, a.controlStream)
	a.Close()
}

func sameEndpoint(sender, relay spec.Destination) bool {
	senderIP, senderIsIP := sender.IP()
	relayIP, relayIsIP := relay.IP()
	return senderIsIP && relayIsIP && sender.Port() == relay.Port() && netip.Addr.Compare(senderIP.Unmap(), relayIP.Unmap()) == 0
}
