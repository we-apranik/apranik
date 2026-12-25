package builder_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/we-apranik/apranik/core/blueprint"
	"github.com/we-apranik/apranik/core/builder"
	"github.com/we-apranik/apranik/core/component"
	"github.com/we-apranik/apranik/core/route/handler"
	"github.com/we-apranik/apranik/core/route/router"
	"github.com/we-apranik/apranik/spec"
)

// An Apranik SOCKS5 inbound whose handler sends to freedom: the far end of a
// SOCKS5 outbound's UDP ASSOCIATE.
func startSOCKS5Server(t *testing.T, serverSettings string) (port uint16) {
	t.Helper()
	port = freeLoopbackPort(t)
	serverBlueprint := parseConfig(t, fmt.Sprintf(`{
		"version": 1,
		"inbounds": [{ "tag": "socks-in", "listen": "127.0.0.1", "port": %d, "network": "tcp",
			"transport": [{ "type": "tcp" }], "protocol": { "type": "socks5", "settings": %s } }],
		"outbounds": [{ "tag": "freedom", "protocol": { "type": "freedom" } }]
	}`, port, serverSettings))

	built, err := builder.New(blueprint.Log{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { built.Close() })
	freedom, err := built.BuildOutbound(serverBlueprint.Outbounds[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { freedom.Close() })
	inbound, err := built.BuildInbound(serverBlueprint.Inbounds[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { inbound.Close() })
	if err := inbound.Activate(context.Background(), handler.New(router.NewWithDefaultOutbound(freedom), handler.Config{})); err != nil {
		t.Fatal(err)
	}
	return port
}

func buildSOCKS5Client(t *testing.T, serverPort uint16, clientSettings string) component.Outbound {
	t.Helper()
	clientBlueprint := parseConfig(t, fmt.Sprintf(`{
		"version": 1,
		"outbounds": [{ "tag": "socks-out", "server": "127.0.0.1", "server_port": %d,
			"transport": [{ "type": "tcp" }], "protocol": { "type": "socks5", "settings": %s } }]
	}`, serverPort, clientSettings))

	built, err := builder.New(blueprint.Log{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { built.Close() })
	outbound, err := built.BuildOutbound(clientBlueprint.Outbounds[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { outbound.Close() })
	return outbound
}

func TestASOCKS5OutboundCarriesTCPAndUDP(t *testing.T) {
	outbound := buildSOCKS5Client(t, startSOCKS5Server(t, `{}`), `{}`)

	if !carriesNetwork(outbound, spec.NetworkUDP) {
		t.Fatalf("a socks5 outbound lists %v, want UDP among them", outbound.Networks())
	}
	checkTCPThrough(t, outbound)
	checkUDPThrough(t, outbound)
}

func TestASOCKS5OutboundCarriesOneUDPSessionToTwoDestinations(t *testing.T) {
	checkOneUDPSessionToTwoDestinations(t, buildSOCKS5Client(t, startSOCKS5Server(t, `{}`), `{}`))
}

func TestASOCKS5OutboundLogsInForUDPToo(t *testing.T) {
	serverPort := startSOCKS5Server(t, `{ "users": [{ "name": "alice", "password": "secret" }] }`)
	checkUDPThrough(t, buildSOCKS5Client(t, serverPort, `{ "username": "alice", "password": "secret" }`))
}

func carriesNetwork(outbound component.Outbound, network spec.Network) bool {
	for _, carried := range outbound.Networks() {
		if carried == network {
			return true
		}
	}
	return false
}

func TestASOCKS5ServerWithoutUDPRelayRefusesTheAssociation(t *testing.T) {
	outbound := buildSOCKS5Client(t, startSOCKS5Server(t, `{ "udp_relay": false }`), `{}`)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if datagram, err := outbound.CreateDatagram(ctx, spec.Metadata{Network: spec.NetworkUDP}); err == nil {
		datagram.Close()
		t.Error("CreateDatagram succeeded against a server that refuses UDP ASSOCIATE")
	}
}
