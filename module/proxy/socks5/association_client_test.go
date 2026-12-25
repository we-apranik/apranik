package socks5_test

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/we-apranik/apranik/module/proxy/socks5"
	"github.com/we-apranik/apranik/module/proxy/socks5/wire"
	"github.com/we-apranik/apranik/spec"
)

type tcpStream struct{ *net.TCPConn }

func (s tcpStream) CloseWrite() error { return s.TCPConn.CloseWrite() }

// A proxy that answers UDP ASSOCIATE with the given reply code and announces
// the given relay address, or 0.0.0.0 with the relay's port when announced is
// empty. Closing the returned control connection ends the association.
type fakeAssociateProxy struct {
	relay         *net.UDPConn
	clientControl spec.Stream
	proxyControl  net.Conn
}

func startFakeAssociateProxy(t *testing.T, replyCode byte, announceUnspecified bool) fakeAssociateProxy {
	t.Helper()

	relay, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { relay.Close() })

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	accepted := make(chan net.Conn, 1)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		accepted <- connection

		greeting := make([]byte, 3)
		io.ReadFull(connection, greeting)
		connection.Write([]byte{0x05, 0x00})
		request := make([]byte, 10)
		io.ReadFull(connection, request)

		address := []byte{127, 0, 0, 1}
		if announceUnspecified {
			address = []byte{0, 0, 0, 0}
		}
		port := relay.LocalAddr().(*net.UDPAddr).Port
		reply := append([]byte{0x05, replyCode, 0x00, 0x01}, address...)
		connection.Write(append(reply, byte(port>>8), byte(port)))
	}()

	client, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })

	proxyControl := <-accepted
	t.Cleanup(func() { proxyControl.Close() })
	return fakeAssociateProxy{relay: relay, clientControl: tcpStream{client.(*net.TCPConn)}, proxyControl: proxyControl}
}

func newAssociationClient(t *testing.T) spec.UDPAssociateClient {
	t.Helper()

	client, err := (&socks5.Proxy{Settings: socks5.Settings{UDPRelay: true}}).NewUDPAssociateClient()
	if err != nil {
		t.Fatal(err)
	}
	client.SetAssociateSocket(localAssociateSocket(t))
	return client
}

func requestAssociation(t *testing.T, proxy fakeAssociateProxy) (spec.Datagram, error) {
	t.Helper()
	return newAssociationClient(t).RequestAssociation(context.Background(), proxy.clientControl, spec.Metadata{Network: spec.NetworkUDP})
}

func TestAnAssociationWrapsDatagramsInTheUDPHeaderBothWays(t *testing.T) {
	proxy := startFakeAssociateProxy(t, 0x00, true)
	association, err := requestAssociation(t, proxy)
	if err != nil {
		t.Fatalf("RequestAssociation: %v", err)
	}
	t.Cleanup(func() { association.Close() })

	if _, err := association.WriteTo([]byte("ping"), ipDst("1.1.1.1", 53)); err != nil {
		t.Fatal(err)
	}

	received := make([]byte, 64)
	proxy.relay.SetReadDeadline(time.Now().Add(5 * time.Second))
	size, from, err := proxy.relay.ReadFromUDPAddrPort(received)
	if err != nil {
		t.Fatalf("the relay received nothing: %v", err)
	}
	wantRequest := append([]byte{0, 0, 0, 0x01, 1, 1, 1, 1, 0, 53}, "ping"...)
	if string(received[:size]) != string(wantRequest) {
		t.Errorf("the relay received % X, want % X", received[:size], wantRequest)
	}

	reply := append([]byte{0, 0, 0, 0x01, 9, 9, 9, 9, 0, 53}, "pong"...)
	if _, err := proxy.relay.WriteToUDPAddrPort(reply, from); err != nil {
		t.Fatal(err)
	}
	payload := make([]byte, 64)
	size, source, err := association.ReadFrom(payload)
	if err != nil {
		t.Fatalf("ReadFrom: %v", err)
	}
	if string(payload[:size]) != "pong" || source != ipDst("9.9.9.9", 53) {
		t.Errorf("read %q from %s, want %q from 9.9.9.9:53", payload[:size], source, "pong")
	}
}

func TestAnAssociationIgnoresFragmentsAndStrangers(t *testing.T) {
	proxy := startFakeAssociateProxy(t, 0x00, true)
	association, err := requestAssociation(t, proxy)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { association.Close() })

	association.WriteTo([]byte("x"), ipDst("1.1.1.1", 53))
	received := make([]byte, 64)
	proxy.relay.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, clientSocket, err := proxy.relay.ReadFromUDPAddrPort(received)
	if err != nil {
		t.Fatal(err)
	}

	stranger, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stranger.Close() })

	header := []byte{0, 0, 0, 0x01, 9, 9, 9, 9, 0, 53}
	stranger.WriteToUDPAddrPort(append(append([]byte{}, header...), "stranger"...), clientSocket)
	fragment := append([]byte{0, 0, 1}, header[3:]...)
	proxy.relay.WriteToUDPAddrPort(append(fragment, "fragment"...), clientSocket)
	proxy.relay.WriteToUDPAddrPort(append(append([]byte{}, header...), "real"...), clientSocket)

	payload := make([]byte, 64)
	size, _, err := association.ReadFrom(payload)
	if err != nil || string(payload[:size]) != "real" {
		t.Errorf("read %q, %v; want %q, the first datagram that is neither from a stranger nor a fragment", payload[:size], err, "real")
	}
}

func TestAnAssociationEndsWhenTheProxyClosesTheControlStream(t *testing.T) {
	proxy := startFakeAssociateProxy(t, 0x00, true)
	association, err := requestAssociation(t, proxy)
	if err != nil {
		t.Fatal(err)
	}

	proxy.proxyControl.Close()

	read := make(chan error, 1)
	go func() {
		_, _, err := association.ReadFrom(make([]byte, 64))
		read <- err
	}()
	select {
	case err := <-read:
		if err == nil {
			t.Error("ReadFrom succeeded after the control stream closed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the datagram kept reading after the proxy closed the control stream")
	}
}

func TestClosingAnAssociationClosesTheControlStream(t *testing.T) {
	proxy := startFakeAssociateProxy(t, 0x00, true)
	association, err := requestAssociation(t, proxy)
	if err != nil {
		t.Fatal(err)
	}

	association.Close()

	proxy.proxyControl.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := proxy.proxyControl.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Errorf("the proxy read %v from the control stream, want EOF after the association closed", err)
	}
}

func TestARefusedAssociationOpensNoSocket(t *testing.T) {
	proxy := startFakeAssociateProxy(t, 0x07, false)
	opened := false
	client, err := (&socks5.Proxy{}).NewUDPAssociateClient()
	if err != nil {
		t.Fatal(err)
	}
	client.SetAssociateSocket(func(context.Context) (spec.Datagram, error) {
		opened = true
		return nil, errors.New("should not be asked")
	})

	_, err = client.RequestAssociation(context.Background(), proxy.clientControl, spec.Metadata{Network: spec.NetworkUDP})
	var replyError *wire.ReplyError
	if !errors.As(err, &replyError) || replyError.Code != wire.ReplyCommandNotSupported {
		t.Fatalf("RequestAssociation = %v, want the proxy's X'07' refusal", err)
	}
	if opened {
		t.Error("a socket was opened for an association the proxy refused")
	}
}

func TestAnAssociationNeedsASocketFromCore(t *testing.T) {
	proxy := startFakeAssociateProxy(t, 0x00, false)
	client, err := (&socks5.Proxy{}).NewUDPAssociateClient()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.RequestAssociation(context.Background(), proxy.clientControl, spec.Metadata{Network: spec.NetworkUDP}); err == nil {
		t.Error("RequestAssociation succeeded with no socket granted")
	}
}

func TestAnOutboundTakesUsernameAndPasswordNotUsersForAssociationToo(t *testing.T) {
	proxy := &socks5.Proxy{Settings: socks5.Settings{Users: []socks5.User{{Name: "u", Password: "p"}}}}
	if _, err := proxy.NewUDPAssociateClient(); err == nil {
		t.Error("a client was built from an inbound's users")
	}
}
