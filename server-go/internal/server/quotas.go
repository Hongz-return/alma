package server

import (
	"context"
	"os"

	"github.com/yetone/alma/server-go/internal/acproutes"
	"github.com/yetone/alma/server-go/internal/claudesub"
	"github.com/yetone/alma/server-go/internal/herdrtranscript"
	"github.com/yetone/alma/server-go/internal/quotas"
)

// quotas gathers what is left on each account, for the sidebar.
func (s *Server) quotas(claude *claudesub.Service, acp *acproutes.Service) *quotas.Service {
	home := func() string { h, _ := os.UserHomeDir(); return h }
	service := &quotas.Service{Sources: []quotas.Source{
		quotas.Claude(home, claude.IsAuthenticated, claude.Quota),
		quotas.Codex(func() []string {
			return herdrtranscript.CodexHomes(home(), home(), os.Getenv("CODEX_HOME"), herdrtranscript.SeenCodexHomes())
		}, acp.ReadCodexLimits),
		quotas.Agy(home, acp.ReadAgyUsage),
		quotas.Magpie(s.Providers.MagpieQuotaCards),
	}}
	if acp.Host.GOOS == "windows" {
		acp.AgyProfiles = s.Providers.AgyQuotaProfiles
		service.Profiles = func(ctx context.Context) (sources []quotas.Source) {
			for _, p := range acp.AgyProfiles(ctx) {
				sources = append(sources, quotas.AgyProfile(p, acp.ReadAgyProfile))
			}
			return sources
		}
	}
	return service
}
