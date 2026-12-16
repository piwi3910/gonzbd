// Package servers manages Usenet server definitions, their live fetchers,
// per-server statistics, quotas and connection tests.
package servers

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntp"
)

// Server roles.
const (
	RolePrimary  = "primary"
	RoleFallback = "fallback"
)

// Quota periods.
const (
	PeriodNone    = "none"
	PeriodDaily   = "daily"
	PeriodWeekly  = "weekly"
	PeriodMonthly = "monthly"
	// PeriodBlock is a prepaid block of bytes that never resets.
	PeriodBlock = "block"
)

// Address families a server can be reached over.
const (
	IPAuto = "auto"
	IPv4   = "ipv4"
	IPv6   = "ipv6"
)

// Cost bases.
const (
	CostPerBlock = "block" // the amount buys the whole quota once
	CostPerMonth = "month" // the amount is paid every month
)

// Cost is what a server costs, so the UI can show a cost per GB.
type Cost struct {
	Amount   float64
	Currency string // ISO 4217 code, upper case
	Per      string // CostPerBlock or CostPerMonth
}

// DefaultPipelineDepth is the pipeline depth of a server added without one:
// the most BODY requests outstanding on a connection. A connection that waits
// for each reply before asking for the next is idle for a round trip per
// article, so on a provider that is not next door a deeper pipeline is the
// larger share of the speed (bytes in flight = connections x depth x article
// size). A server that does not take pipelining is detected and falls back to
// depth 1 by itself (nntp.Pool).
const DefaultPipelineDepth = 8

// Server is one configured Usenet server.
type Server struct {
	ID            string
	Name          string
	Host          string
	Port          int
	TLS           bool
	Username      string
	Password      string
	MaxConns      int
	PipelineDepth int
	Priority      int
	Role          string // RolePrimary or RoleFallback
	Enabled       bool
	RetentionDays int
	// SkipPastRetention stops the engine asking this server for articles older
	// than RetentionDays (GONZBD-180). Off, retention only orders servers.
	SkipPastRetention bool
	// Required pauses downloads while the server is unreachable (GONZBD-179).
	// Optional skips the server for a back-off period after repeated
	// connection failures. A server is at most one of them.
	Required, Optional bool
	// ProviderGroup names the provider the entry belongs to. Entries with the
	// same group (and, without one, the same account) hold the same articles,
	// so one that reported an article missing spares the rest the lookup.
	ProviderGroup string
	// AccountID names the shared provider account this entry belongs to
	// ("" = its own). Account and AccountMaxConns are the account's name and
	// allowance as read from the database. On write, a server without an
	// AccountID may still name an Account and state its AccountMaxConns,
	// which finds or creates that account.
	AccountID       string
	Account         string
	AccountMaxConns int
	// IPVersion is the address family used to reach the server: IPAuto,
	// IPv4 or IPv6 (GONZBD-183).
	IPVersion string
	// Proxy is a SOCKS5 proxy for this server only
	// (socks5://[user:password@]host:port); "" uses the global news server
	// proxy, if one is set. It can carry credentials.
	Proxy string
	// Endpoints are the addresses the server can be reached at, in order of
	// preference; the first is the primary and Host, Port and TLS mirror it.
	// On write a nil list means "keep the stored endpoints" (a new server gets
	// the one its host and port describe).
	Endpoints []Endpoint
	// EndpointMode is how the endpoints share the connections: EndpointFailover
	// (default) or EndpointBalance.
	EndpointMode string
	// EndpointTuning lets the adaptive tuner reorder the endpoints (nil on
	// write: keep the stored value; a new server: on). EndpointDistinctSpools
	// says the endpoints hold different articles (nil: keep; new: off).
	EndpointTuning, EndpointDistinctSpools *bool
	// EffectiveProxy is the proxy connections actually use: Proxy, else the
	// global one. It is filled in by the Manager and not stored.
	EffectiveProxy string
	QuotaBytes     int64  // 0 = no quota
	QuotaPeriod    string // PeriodNone, PeriodDaily, PeriodWeekly, PeriodMonthly
	QuotaResetDay  int    // day of month (1-28) for monthly, weekday (0=Sunday) for weekly
	Cost           *Cost  // nil = not set
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ValidationError names the offending field and says what is wrong in plain
// language.
type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

func bad(field, format string, a ...any) error {
	return &ValidationError{Field: field, Msg: fmt.Sprintf(format, a...)}
}

// ErrNotFound is returned when a server id does not exist.
var ErrNotFound = errors.New("servers: server not found")

// normalize fills defaults and validates. It mutates s.
func (s *Server) normalize() error {
	if err := s.normalizeEndpoints(); err != nil {
		return err
	}
	s.Host = strings.TrimSpace(s.Host)
	s.Name = strings.TrimSpace(s.Name)
	if s.Host == "" {
		return bad("host", "the host name is required")
	}
	if s.Name == "" {
		s.Name = s.Host
	}
	if s.Port < 1 || s.Port > 65535 {
		return bad("port", "the port must be between 1 and 65535")
	}
	if s.MaxConns < 1 {
		return bad("max_conns", "at least one connection is required")
	}
	if s.PipelineDepth == 0 {
		s.PipelineDepth = DefaultPipelineDepth
	}
	if s.PipelineDepth < 1 {
		return bad("pipeline_depth", "the pipeline depth must be at least 1")
	}
	if s.Role == "" {
		s.Role = RolePrimary
	}
	if s.Role != RolePrimary && s.Role != RoleFallback {
		return bad("role", "the role must be %q or %q", RolePrimary, RoleFallback)
	}
	switch s.IPVersion {
	case "":
		s.IPVersion = IPAuto
	case IPAuto, IPv4, IPv6:
	default:
		return bad("ip_version", "choose auto, ipv4 or ipv6")
	}
	s.Proxy = strings.TrimSpace(s.Proxy)
	if _, err := nntp.ParseProxy(s.Proxy); err != nil {
		return bad("proxy", "%s", err.Error())
	}
	if s.RetentionDays < 0 {
		return bad("retention_days", "retention cannot be negative")
	}
	if s.Required && s.Optional {
		return bad("optional", "a server cannot be both required and optional")
	}
	s.ProviderGroup = strings.TrimSpace(s.ProviderGroup)
	if len(s.ProviderGroup) > 64 {
		return bad("provider_group", "the group name is at most 64 characters")
	}
	if s.AccountID == "" {
		if s.Account == "" && s.AccountMaxConns != 0 {
			return bad("account_max_conns", "set an account name to share a connection limit")
		}
		if s.Account != "" && s.AccountMaxConns < 1 {
			return bad("account_max_conns", "an account needs a shared connection limit of at least 1")
		}
	}
	if err := s.normalizeCost(); err != nil {
		return err
	}
	return s.normalizeQuota()
}

func (s *Server) normalizeCost() error {
	c := s.Cost
	if c == nil {
		return nil
	}
	c.Currency = strings.ToUpper(strings.TrimSpace(c.Currency))
	if c.Amount < 0 || math.IsNaN(c.Amount) || math.IsInf(c.Amount, 0) {
		return bad("cost", "the cost amount cannot be negative")
	}
	if len(c.Currency) != 3 || strings.Trim(c.Currency, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return bad("cost", "the currency must be a three letter code such as USD")
	}
	if c.Per != CostPerBlock && c.Per != CostPerMonth {
		return bad("cost", "the cost must be per %q or %q", CostPerBlock, CostPerMonth)
	}
	return nil
}

func (s *Server) normalizeQuota() error {
	if s.QuotaPeriod == "" {
		s.QuotaPeriod = PeriodNone
	}
	if s.QuotaBytes < 0 {
		return bad("quota_bytes", "the quota cannot be negative")
	}
	switch s.QuotaPeriod {
	case PeriodNone:
		if s.QuotaBytes != 0 {
			return bad("quota_period", "choose daily, weekly or monthly for a quota")
		}
		s.QuotaResetDay = 0
	case PeriodDaily, PeriodBlock:
		s.QuotaResetDay = 0
	case PeriodWeekly:
		if s.QuotaResetDay < 0 || s.QuotaResetDay > 6 {
			return bad("quota_reset_day", "the weekday must be 0 (Sunday) to 6 (Saturday)")
		}
	case PeriodMonthly:
		if s.QuotaResetDay < 1 || s.QuotaResetDay > 28 {
			return bad("quota_reset_day", "the day of month must be between 1 and 28")
		}
	default:
		return bad("quota_period", "the period must be none, daily, weekly, monthly or block")
	}
	return nil
}

// fetcherKey identifies the settings that require rebuilding the fetcher.
//
// The endpoints enter the key by what they are (id, address, label), not by
// their order, the mode or the spool flag: a reordering by the tuner or a
// change of mode is applied to the live fetcher without dropping connections.
func (s Server) fetcherKey() string {
	eps := make([]string, 0, len(s.Endpoints))
	for _, e := range s.Endpoints {
		eps = append(eps, fmt.Sprintf("%s=%s:%d:%t:%s", e.ID, e.Host, e.Port, e.TLS, e.Label))
	}
	sort.Strings(eps)
	return fmt.Sprintf("%s|%d|%t|%s|%s|%d|%d|%s|%s|%s|%s", s.Host, s.Port, s.TLS, s.Username, s.Password, s.MaxConns, s.PipelineDepth, s.AccountID, s.IPVersion, s.EffectiveProxy, strings.Join(eps, ","))
}

// IPNumber is the family as nntp.Config.IPVersion: 4, 6 or 0 for either.
func (s Server) IPNumber() int {
	switch s.IPVersion {
	case IPv4:
		return 4
	case IPv6:
		return 6
	}
	return 0
}

// Normalized returns s with defaults filled in and validated by the same
// rules Create applies, without touching s. The SABnzbd import uses it to
// check a mapped server before writing it.
func (s Server) Normalized() (Server, error) {
	err := s.normalize()
	return s, err
}

// group is the provider group the engine treats the entry as part of: its
// ProviderGroup, else its shared account (entries on one account hold the same
// articles), else none.
func (s Server) group() string {
	if s.ProviderGroup != "" {
		return "g:" + s.ProviderGroup
	}
	if s.AccountID != "" {
		return "a:" + s.AccountID
	}
	return ""
}
