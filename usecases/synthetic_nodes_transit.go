package usecases

import (
	"context"

	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// ListL3Networks returns the network's L3 VPNs and intranet nodes as L3 transit networks (CanReceiveTraffic false and true),
// on either Forward line. It reads the L3 transit networks routes only when the configured capability profile lists
// CapabilityL3TransitNetworks supported (what earlier calls observed does not count, so one call never changes the next), and the L3 VPN and intranet node routes in every other case, including with no
// profile. It never tries one family and falls back to the other: an error is the chosen family's. The default suits the
// released line; on a master build that has removed the old routes, set a profile (forward.ProfileFromVersion).
func (s *SyntheticNodes) ListL3Networks(ctx context.Context, networkID string) ([]domain.L3TransitNetwork, *ports.Response, error) {
	if err := s.failClosed(); err != nil {
		return nil, nil, err
	}
	if s.capabilities != nil && s.capabilities.Profile().Features[domain.CapabilityL3TransitNetworks] == domain.CapabilitySupported {
		return s.ListL3TransitNetworks(ctx, networkID)
	}
	vpns, resp, err := s.ListL3VPNs(ctx, networkID)
	if err != nil {
		return nil, resp, err
	}
	intranets, resp, err := s.ListIntranetNodes(ctx, networkID)
	if err != nil {
		return nil, resp, err
	}
	out := make([]domain.L3TransitNetwork, 0, len(vpns)+len(intranets))
	for _, node := range vpns {
		out = append(out, asL3Network(node, false))
	}
	for _, node := range intranets {
		out = append(out, asL3Network(node, true))
	}
	return out, resp, nil
}

// asL3Network is an L3 VPN or intranet node in the shape of an L3 transit network.
func asL3Network(node domain.SyntheticNode, canReceiveTraffic bool) domain.L3TransitNetwork {
	out := domain.L3TransitNetwork{
		Name:              node.Name,
		CanReceiveTraffic: canReceiveTraffic,
		Connections:       asConnections(node.Connections),
		QueryID:           node.QueryID,
	}
	if r := node.QueryResult; r != nil {
		out.QueryResult = &domain.SyntheticConnectionsResult{Connections: asConnections(r.Connections), Error: r.Error}
	}
	return out
}

func asConnections(in []domain.SyntheticNodeConn) []domain.SyntheticConnection {
	out := make([]domain.SyntheticConnection, 0, len(in))
	for _, c := range in {
		out = append(out, domain.SyntheticConnection{
			UplinkPort:             c.UplinkPort,
			GatewayPort:            c.GatewayPort,
			VLAN:                   c.Vlan,
			Name:                   c.Name,
			VRF:                    c.VRF,
			Site:                   c.Site,
			SubnetAutoDiscovery:    c.SubnetAutoDiscovery,
			Subnets:                c.Subnets,
			AdvertisesDefaultRoute: c.AdvertisesDefaultRoute,
			PeerIPs:                c.PeerIPs,
			BackdoorLinkPorts:      c.BackdoorLinkPorts,
		})
	}
	return out
}
