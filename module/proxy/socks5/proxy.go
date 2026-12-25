package socks5

import "github.com/we-apranik/apranik/spec"

type Proxy struct{ Settings }

func (*Proxy) Info() spec.ModuleInfo {
	return spec.ModuleInfo{Name: "socks5", Description: "SOCKS5 proxy (RFC 1928), with UDP ASSOCIATE"}
}

func (p *Proxy) NewStreamServer() (spec.StreamProxyServer, error) {
	if err := p.checkAsServer(); err != nil {
		return nil, err
	}
	users := make([]user, len(p.Users))
	for index, configured := range p.Users {
		users[index] = newUser(configured)
	}
	server := &streamServer{
		udpRelay:         p.UDPRelay,
		handshakeTimeout: p.handshakeTimeout(),
		maxDatagramSize:  p.maxDatagramSize(),
	}
	server.users.Store(&users)
	return server, nil
}

func (p *Proxy) NewStreamClient() (spec.StreamProxyClient, error) {
	if err := p.checkAsClient(); err != nil {
		return nil, err
	}
	return &streamClient{
		username:         p.Username,
		password:         p.Password.Reveal(),
		handshakeTimeout: p.handshakeTimeout(),
	}, nil
}

var _ spec.UDPAssociateClientProvider = (*Proxy)(nil)

// What an outbound uses for a UDP session: the same login as NewStreamClient's
// CONNECT client, then UDP ASSOCIATE. An inbound's UDP is the server's Associate.
func (p *Proxy) NewUDPAssociateClient() (spec.UDPAssociateClient, error) {
	if err := p.checkAsClient(); err != nil {
		return nil, err
	}
	return &associationClient{
		streamClient: streamClient{
			username:         p.Username,
			password:         p.Password.Reveal(),
			handshakeTimeout: p.handshakeTimeout(),
		},
		maxDatagramSize: p.maxDatagramSize(),
	}, nil
}

func NewProxyModule() spec.StreamProxyModule {
	return &Proxy{Settings: Settings{UDPRelay: true}}
}
