package spec

import "context"

// UDPAssociateSocketFunc opens the second socket SOCKS5 UDP ASSOCIATE needs:
// handshake arrives on TCP, but payload needs a separate UDP socket whose
// address is reported back over that TCP. Granted to an inbound's proxy
// server, by core, at construction.
type UDPAssociateSocketFunc func(ctx context.Context) (Datagram, error)

// UDPAssociateSocketSetter is what both ends of a UDP ASSOCIATE hand-off share:
// core grants the socket function once, at construction, and reads no role.
type UDPAssociateSocketSetter interface {
	SetAssociateSocket(socket UDPAssociateSocketFunc)
}

// UDPAssociateServer is the opt-in hook for a stream proxy server that binds
// a datagram socket mid-handshake -- SOCKS5 UDP ASSOCIATE. Core discovers it by
// type assertion on the StreamProxyServer; an implementation should assert it
// at compile time, so a change here breaks the build rather than UDP.
//
// AcceptStream cannot return a Datagram, so a server signals the handoff by
// returning ErrUDPAssociationRequested. Core then grants the socket function
// once, at construction, through SetAssociateSocket, and calls Associate on
// the same control stream. Associate must open the socket, reply and return
// rather than block for the session's lifetime; core owns the session from
// there, and ends it when the control stream closes.
type UDPAssociateServer interface {
	UDPAssociateSocketSetter
	Associate(ctx context.Context, controlStream Stream, metadata Metadata) (Datagram, error)
}

// UDPAssociateClient is the outbound half of the same hand-off: a proxy client whose datagrams do not travel on its stream. The stream only
// opens and keeps the association (SOCKS5's TCP control connection); the
// datagrams use a second local socket, and the association ends when the
// stream closes.
//
// Core discovers it on the client a UDPAssociateClientProvider builds,
// grants the same socket function the inbound's server gets, once at
// construction, through SetAssociateSocket, and calls RequestAssociation on a
// stream it dialled to the proxy server. RequestAssociation sends the request,
// reads where to send, and returns once the association is open. The Datagram
// it returns reads and writes the real destinations, and reports itself closed
// when the stream ends; closing it closes the stream and the socket.
//
// Like the server's socket, the socket is bound, never dialled to a
// destination: an exception to "proxy protocols never construct a transport"
// that the server side already makes.
type UDPAssociateClient interface {
	UDPAssociateSocketSetter
	RequestAssociation(ctx context.Context, controlStream Stream, metadata Metadata) (Datagram, error)
}

// UDPAssociateClientProvider is optional on a StreamProxyModule, like
// MuxCoolConfigurable. The module, not only its client, says so, because
// config.Check must know which outbounds can carry UDP before anything is built.
type UDPAssociateClientProvider interface {
	NewUDPAssociateClient() (UDPAssociateClient, error)
}
