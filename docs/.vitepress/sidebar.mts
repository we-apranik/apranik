import type { DefaultTheme } from "vitepress";

export const sidebar: DefaultTheme.Sidebar = {
  "/get-started/": [
    {
      text: "Introduction",
      items: [
        { text: "What is Apranik", link: "/get-started/overview" },
        { text: "Install and run", link: "/get-started/install" },
        { text: "First configuration", link: "/get-started/first-configuration" },
        { text: "FAQ", link: "/get-started/faq" },
        { text: "Security", link: "/get-started/security" },
      ],
    },
  ],
  "/scenarios/": [
    { text: "Scenarios", link: "/scenarios/" },
    {
      text: "Basic setups",
      items: [
        { text: "Run a local proxy with no server", link: "/scenarios/local-proxy" },
        { text: "Run Trojan over TLS", link: "/scenarios/trojan-over-tls" },
        { text: "Run VLESS over TLS", link: "/scenarios/vless-over-tls" },
      ],
    },
    {
      text: "Getting past blocking",
      items: [
        { text: "Run Trojan over WebSocket behind a CDN", link: "/scenarios/trojan-over-websocket-cdn" },
        { text: "Hide the server name", link: "/scenarios/hide-the-server-name" },
      ],
    },
    {
      text: "Routing and DNS",
      items: [
        { text: "Send Iranian sites direct", link: "/scenarios/split-routing-for-iran" },
        { text: "Route by the name inside TLS", link: "/scenarios/route-by-tls-name" },
        { text: "Resolve names through the proxy", link: "/scenarios/dns-through-the-proxy" },
      ],
    },
    {
      text: "Several servers",
      items: [
        { text: "Switch between servers automatically", link: "/scenarios/automatic-failover" },
        { text: "Choose the server from a dashboard", link: "/scenarios/choose-a-server-by-hand" },
      ],
    },
    {
      text: "Running a server",
      items: [
        { text: "Serve several users and manage them live", link: "/scenarios/several-users" },
        { text: "Run behind a load balancer", link: "/scenarios/behind-a-load-balancer" },
      ],
    },
  ],
  "/configuration/": [
    {
      text: "General",
      items: [
        { text: "The config file", link: "/configuration/" },
      ],
    },
    {
      text: "Log",
      collapsed: true,
      items: [{ text: "Where logs go", link: "/configuration/log" }],
    },
    {
      text: "Datasets",
      collapsed: true,
      items: [{ text: "What is a dataset", link: "/configuration/datasets" }],
    },
    {
      text: "DNS",
      collapsed: true,
      items: [
        { text: "How DNS works", link: "/configuration/dns/" },
        { text: "DNS server", link: "/configuration/dns/server" },
        { text: "UDP", link: "/configuration/dns/udp" },
        { text: "TCP", link: "/configuration/dns/tcp" },
        { text: "DoT", link: "/configuration/dns/dot" },
        { text: "DoH", link: "/configuration/dns/doh" },
        { text: "System", link: "/configuration/dns/system" },
        { text: "DNS rule", link: "/configuration/dns/rule" },
      ],
    },
    {
      text: "Inbound",
      collapsed: true,
      items: [
        { text: "What is an inbound", link: "/configuration/inbound/" },
        { text: "Users", link: "/configuration/inbound/users" },
        {
          text: "Built-in",
          collapsed: true,
          items: [{ text: "Mixed", link: "/configuration/inbound/mixed" }],
        },
      ],
    },
    {
      text: "Outbound",
      collapsed: true,
      items: [
        { text: "What is an outbound", link: "/configuration/outbound/" },
        {
          text: "Built-in",
          collapsed: true,
          items: [
            { text: "Freedom", link: "/configuration/outbound/freedom" },
            {
              text: "Groups",
              collapsed: true,
              items: [
                { text: "What is a group", link: "/configuration/outbound/groups" },
                { text: "URLTest", link: "/configuration/outbound/urltest" },
                { text: "Fallback", link: "/configuration/outbound/fallback" },
                { text: "Selector", link: "/configuration/outbound/selector" },
              ],
            },
          ],
        },
      ],
    },
    {
      text: "Routing",
      collapsed: true,
      items: [
        { text: "How routing works", link: "/configuration/routing/" },
        { text: "Rule", link: "/configuration/routing/rule" },
        { text: "Action", link: "/configuration/routing/action" },
        { text: "Sniffing", link: "/configuration/routing/sniffing" },
      ],
    },
    {
      text: "Stats",
      collapsed: true,
      items: [
        { text: "What is counted", link: "/configuration/stats/" },
        { text: "Counters", link: "/configuration/stats/counters" },
      ],
    },
    {
      text: "API",
      collapsed: true,
      items: [
        { text: "What are APIs", link: "/configuration/api/" },
        { text: "Clash API", link: "/configuration/api/clash" },
        { text: "Clash API endpoints", link: "/configuration/api/clash-endpoints" },
      ],
    },
    {
      text: "Shared",
      collapsed: true,
      items: [
        {
          text: "Transport",
          collapsed: true,
          items: [
            { text: "How transports stack", link: "/configuration/transport/" },
            { text: "TCP", link: "/configuration/transport/tcp" },
            { text: "UDP", link: "/configuration/transport/udp" },
            { text: "TLS", link: "/configuration/transport/tls" },
            { text: "WebSocket", link: "/configuration/transport/ws" },
            { text: "HTTPUpgrade", link: "/configuration/transport/httpupgrade" },
            { text: "Fragment", link: "/configuration/transport/fragment" },
            { text: "PROXY protocol", link: "/configuration/transport/proxy_protocol" },
            { text: "Client address behind a proxy", link: "/configuration/transport/original_source_ip" },
          ],
        },
        {
          text: "Protocol",
          collapsed: true,
          items: [
            { text: "SOCKS5", link: "/configuration/protocol/socks5" },
            { text: "HTTP", link: "/configuration/protocol/http" },
            { text: "Trojan", link: "/configuration/protocol/trojan" },
            { text: "VLESS", link: "/configuration/protocol/vless" },
          ],
        },
        { text: "Mux.Cool", link: "/configuration/shared/muxcool" },
        { text: "Proxy request timing", link: "/configuration/shared/proxy-request-timing" },
        { text: "Probe", link: "/configuration/shared/probe" },
        { text: "Timeouts", link: "/configuration/shared/timeouts" },
      ],
    },
  ],
  "/how-it-works/": [
    {
      text: "Overview",
      items: [
        { text: "Architecture", link: "/how-it-works/architecture" },
        { text: "Request lifecycle", link: "/how-it-works/request-lifecycle" },
      ],
    },
    {
      text: "Modules and the contract",
      collapsed: true,
      items: [
        { text: "Carriers, addresses and metadata", link: "/how-it-works/carriers-and-addresses" },
        { text: "Transport kinds", link: "/how-it-works/transport-kinds" },
        { text: "Proxy kinds", link: "/how-it-works/proxy-kinds" },
        { text: "Sniffers, DNS servers and APIs", link: "/how-it-works/sniffers-dns-servers-and-apis" },
        { text: "Modules and the registry", link: "/how-it-works/modules-and-the-registry" },
        { text: "Shared helper packages", link: "/how-it-works/shared-helper-packages" },
      ],
    },
    {
      text: "Inside core",
      collapsed: true,
      items: [
        { text: "From config file to running core", link: "/how-it-works/config-to-running-core" },
        { text: "Core packages", link: "/how-it-works/core-packages" },
        { text: "UDP design", link: "/how-it-works/udp-design" },
        { text: "Blueprint", link: "/how-it-works/blueprint" },
        { text: "Builder and startup", link: "/how-it-works/builder-and-startup" },
        { text: "Component roles", link: "/how-it-works/component-roles" },
        { text: "Inbound", link: "/how-it-works/inbound" },
        { text: "Handler", link: "/how-it-works/handler" },
        { text: "Router", link: "/how-it-works/router" },
        { text: "Datasets", link: "/how-it-works/datasets" },
        { text: "Sniffing", link: "/how-it-works/sniffing" },
        { text: "DNS resolver", link: "/how-it-works/dns-resolver" },
        { text: "Relay", link: "/how-it-works/relay" },
        { text: "Outbounds", link: "/how-it-works/outbounds" },
        { text: "Outbound groups", link: "/how-it-works/outbound-groups" },
        { text: "UDP sessions", link: "/how-it-works/udp-sessions" },
        { text: "NAT", link: "/how-it-works/nat" },
        { text: "Resumable UDP sessions", link: "/how-it-works/resumable-udp-sessions" },
        { text: "Statistics", link: "/how-it-works/statistics" },
        { text: "Logging", link: "/how-it-works/logging" },
        { text: "APIs and the core provider", link: "/how-it-works/apis" },
        { text: "Mux.Cool on the wire", link: "/how-it-works/mux-cool" },
      ],
    },
    {
      text: "Glossary",
      items: [{ text: "Glossary", link: "/how-it-works/glossary" }],
    },
  ],
  "/contribute/build-with/": [
    { text: "← All ways to contribute", link: "/contribute/" },
    { text: "Build with Apranik", link: "/contribute/build-with/" },
    { text: "Contribute safely", link: "/contribute/build-with/safety" },
    { text: "Your first module", link: "/contribute/build-with/first-module" },
    {
      text: "Add a module",
      collapsed: true,
      items: [
        { text: "Base stream transport", link: "/contribute/build-with/base-transport" },
        { text: "Overlay transport", link: "/contribute/build-with/overlay-transport" },
        { text: "Proxy protocol", link: "/contribute/build-with/proxy-protocol" },
        { text: "Sniffer", link: "/contribute/build-with/sniffer" },
        { text: "DNS server", link: "/contribute/build-with/dns-server" },
        { text: "API module", link: "/contribute/build-with/api-module" },
      ],
    },
    { text: "Tests", link: "/contribute/build-with/tests" },
    { text: "Pull requests", link: "/contribute/build-with/pull-requests" },
    { text: "Practices", link: "/contribute/build-with/practices" },
    {
      text: "Performance",
      collapsed: true,
      items: [
        { text: "Performance guide", link: "/contribute/build-with/performance" },
        { text: "Performance log", link: "/contribute/build-with/performance-log" },
      ],
    },
    { text: "Good first issues", link: "/contribute/build-with/good-first-issues" },
    { text: "Editing the docs", link: "/contribute/build-with/docs" },
  ],
  "/contribute/build-on/": [
    { text: "← All ways to contribute", link: "/contribute/" },
    { text: "Build on Apranik", link: "/contribute/build-on/" },
    { text: "Generate the config", link: "/contribute/build-on/configure" },
    { text: "Run it", link: "/contribute/build-on/run" },
    { text: "Control it", link: "/contribute/build-on/control" },
    { text: "Upgrade", link: "/contribute/build-on/upgrade" },
  ],
};

export const navigation: DefaultTheme.NavItem[] = [
  { text: "Get started", link: "/get-started/install", activeMatch: "/get-started/" },
  { text: "How it works", link: "/how-it-works/architecture", activeMatch: "/how-it-works/" },
  { text: "Scenarios", link: "/scenarios/", activeMatch: "/scenarios/" },
  { text: "Configuration", link: "/configuration/", activeMatch: "/configuration/" },
  { text: "Contribute", link: "/contribute/", activeMatch: "/contribute/" },
];
