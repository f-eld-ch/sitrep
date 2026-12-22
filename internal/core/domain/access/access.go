package access

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

type IncidentMode string

const (
	OpenOperational IncidentMode = "open_operational"
	Restricted      IncidentMode = "restricted"
)

type Action string

type GlobalAction string

const (
	IncidentRead         Action = "incident.read"
	IncidentWrite        Action = "incident.write"
	IncidentDelete       Action = "incident.delete"
	IncidentClose        Action = "incident.close"
	IncidentReopen       Action = "incident.reopen"
	IncidentManageAccess Action = "incident.manage_access"
	// IncidentExport lets a principal take an incident's data out of the server as a bundle. Like
	// delete it is granted only by an explicit owner or manager role, even on open incidents.
	IncidentExport       Action = "incident.export"
	IncidentLinkParent   Action = "incident.link_parent"
	IncidentUnlinkParent Action = "incident.unlink_parent"
	MessageRead          Action = "message.read"
	MessageWrite         Action = "message.write"
	LayerRead            Action = "layer.read"
	LayerCreate          Action = "layer.create"
	LayerWrite           Action = "layer.write"
	LayerDelete          Action = "layer.delete"
	FeatureWrite         Action = "feature.write"
)

const (
	GroupManage       GlobalAction = "group.manage"
	SystemAdminManage GlobalAction = "system_admin.manage"
)

type Role string

const (
	Owner   Role = "owner"
	Manager Role = "manager"
	Editor  Role = "editor"
	Viewer  Role = "viewer"
)

type PrincipalKind string

const (
	UserPrincipal  PrincipalKind = "user"
	GroupPrincipal PrincipalKind = "group"
	AllPrincipal   PrincipalKind = "all"
)

// AllPrincipalID is the fixed principal ID used when granting access to all users.
const AllPrincipalID = "*"

type Principal struct {
	Kind PrincipalKind `json:"kind"`
	ID   string        `json:"id"`
}

// Grant is a value object pairing a principal with a role.
type Grant struct {
	Principal Principal `json:"principal"`
	Role      Role      `json:"role"`
}

// ValidateGrant returns an error when the grant's principal or role is invalid.
func ValidateGrant(g Grant) error {
	if err := validateGrantPrincipal(g.Principal); err != nil {
		return err
	}

	if !validRole(g.Role) {
		return fmt.Errorf("%w: invalid incident role", shared.ErrInvalidInput)
	}

	return validatePrincipalRole(g.Principal, g.Role)
}

type AccessInitialized struct {
	Mode     IncidentMode `json:"mode"`
	OwnerSub *string      `json:"ownerSub,omitempty"`
}

type RoleGranted struct {
	Principal Principal `json:"principal"`
	Role      Role      `json:"role"`
}

type RoleRevoked struct {
	Principal Principal `json:"principal"`
	Role      Role      `json:"role"`
}

type AccessModeChanged struct {
	Mode IncidentMode `json:"mode"`
}

type IncidentAccess struct {
	root  eventsourcing.Root
	mode  IncidentMode
	roles map[string]map[Role]bool
}

func NewIncidentAccess(id shared.IncidentID) *IncidentAccess {
	a := &IncidentAccess{roles: make(map[string]map[Role]bool)}
	a.root.SetID(uuid.UUID(id))
	eventsourcing.Register(a, AccessInitialized{}, RoleGranted{}, RoleRevoked{}, AccessModeChanged{})

	return a
}

func (a *IncidentAccess) Root() *eventsourcing.Root  { return &a.root }
func (a *IncidentAccess) AggregateType() string      { return "IncidentAccess" }
func (a *IncidentAccess) OwnerIncidentID() uuid.UUID { return a.root.ID() }
func (a *IncidentAccess) Mode() IncidentMode         { return a.mode }
func (a *IncidentAccess) IsOwner(sub string) bool {
	return a.HasRole(Principal{Kind: UserPrincipal, ID: sub}, Owner)
}

func (a *IncidentAccess) HasDirectUserOwner() bool {
	return a.directOwnerCount() > 0
}

// HasAnyOwner returns true when any principal (user or group) holds the Owner role.
// Use this to decide whether an incident is claimable: an incident is ownerless
// only when this returns false.
func (a *IncidentAccess) HasAnyOwner() bool {
	for _, roles := range a.roles {
		if roles[Owner] {
			return true
		}
	}

	return false
}

func (a *IncidentAccess) HasRole(p Principal, role Role) bool {
	return a.roles[principalKey(p)][role]
}

// Grants returns all active (non-revoked) grants held by the aggregate.
func (a *IncidentAccess) Grants() []Grant {
	var grants []Grant

	for key, roleMap := range a.roles {
		kind, id, ok := parsePrincipalKey(key)
		if !ok {
			continue
		}

		p := Principal{Kind: kind, ID: id}

		for role, active := range roleMap {
			if active {
				grants = append(grants, Grant{Principal: p, Role: role})
			}
		}
	}

	return grants
}

// InitializeHidden initializes the access aggregate of an incident that is being copied in:
// restricted, with no owner and no grants, so that no list shows it and nobody can open it
// until the copy is complete and access is granted.
func (a *IncidentAccess) InitializeHidden(actor string, at time.Time) error {
	eventsourcing.TrackChange(a, AccessInitialized{Mode: Restricted, OwnerSub: nil}, at, meta(actor))

	return nil
}

// InitializeTemplate initializes the access aggregate as the default-access template.
// Unlike Initialize, it does not require an owner even in Restricted mode, because
// the template has no real incident to protect.
func (a *IncidentAccess) InitializeTemplate(mode IncidentMode, actor string, at time.Time) error {
	if !validMode(mode) {
		return fmt.Errorf("%w: invalid access mode", shared.ErrInvalidInput)
	}

	eventsourcing.TrackChange(a, AccessInitialized{Mode: mode, OwnerSub: nil}, at, meta(actor))

	return nil
}

func (a *IncidentAccess) Initialize(ownerSub *string, mode IncidentMode, actor string, at time.Time) error {
	if !validMode(mode) {
		return fmt.Errorf("%w: invalid access mode", shared.ErrInvalidInput)
	}

	if ownerSub == nil && mode == Restricted {
		return fmt.Errorf("%w: restricted access requires an owner", shared.ErrInvalidInput)
	}

	if ownerSub != nil && strings.TrimSpace(*ownerSub) == "" {
		return fmt.Errorf("%w: owner subject must not be empty", shared.ErrInvalidInput)
	}

	eventsourcing.TrackChange(a, AccessInitialized{Mode: mode, OwnerSub: ownerSub}, at, meta(actor))

	return nil
}

// GrantRole assigns role to p, replacing any other role the principal
// currently holds on this incident so a principal never holds more than one
// active role per incident.
func (a *IncidentAccess) GrantRole(p Principal, role Role, actor string, at time.Time) error {
	if err := validateGrantPrincipal(p); err != nil {
		return err
	}

	if !validRole(role) {
		return fmt.Errorf("%w: invalid incident role", shared.ErrInvalidInput)
	}

	if err := validatePrincipalRole(p, role); err != nil {
		return err
	}

	if a.HasRole(p, role) {
		return nil
	}

	toRevoke := make([]Role, 0, len(a.roles[principalKey(p)]))
	for existing := range a.roles[principalKey(p)] {
		toRevoke = append(toRevoke, existing)
	}

	for _, existing := range toRevoke {
		if existing == Owner && a.ownerCount() == 1 {
			return fmt.Errorf("%w: cannot replace last owner", shared.ErrForbidden)
		}
	}

	for _, existing := range toRevoke {
		eventsourcing.TrackChange(a, RoleRevoked{Principal: p, Role: existing}, at, meta(actor))
	}

	eventsourcing.TrackChange(a, RoleGranted{Principal: p, Role: role}, at, meta(actor))

	return nil
}

func (a *IncidentAccess) RevokeRole(p Principal, role Role, actor string, at time.Time) error {
	if err := validatePrincipal(p); err != nil {
		return err
	}

	if !validRole(role) {
		return fmt.Errorf("%w: invalid incident role", shared.ErrInvalidInput)
	}

	if !a.HasRole(p, role) {
		return nil
	}

	if role == Owner && a.ownerCount() == 1 {
		return fmt.Errorf("%w: cannot revoke last owner", shared.ErrForbidden)
	}

	eventsourcing.TrackChange(a, RoleRevoked{Principal: p, Role: role}, at, meta(actor))

	return nil
}

func (a *IncidentAccess) ChangeAccessMode(mode IncidentMode, actor string, at time.Time) error {
	if !validMode(mode) {
		return fmt.Errorf("%w: invalid access mode", shared.ErrInvalidInput)
	}

	if a.mode == mode {
		return nil
	}

	// Only an ownerless incident is claimed by the actor. A group that holds Owner counts as an
	// owner: otherwise anyone who may switch an open incident to restricted would become its owner
	// without being one, skipping the rule that only an owner hands out Owner.
	if mode == Restricted && !a.HasAnyOwner() {
		if err := a.GrantRole(Principal{Kind: UserPrincipal, ID: actor}, Owner, actor, at); err != nil {
			return err
		}
	}

	eventsourcing.TrackChange(a, AccessModeChanged{Mode: mode}, at, meta(actor))

	return nil
}

func (a *IncidentAccess) Transition(e eventsourcing.Event) error {
	switch d := e.Data.(type) {
	case AccessInitialized:
		a.mode = d.Mode
		if d.OwnerSub != nil {
			a.addRole(Principal{Kind: UserPrincipal, ID: *d.OwnerSub}, Owner)
		}
	case RoleGranted:
		a.addRole(d.Principal, d.Role)
	case RoleRevoked:
		delete(a.roles[principalKey(d.Principal)], d.Role)
	case AccessModeChanged:
		a.mode = d.Mode
	default:
		return fmt.Errorf("access.Transition: unhandled event type %T", e.Data)
	}

	return nil
}

func (a *IncidentAccess) ownerCount() int {
	count := 0

	for _, roles := range a.roles {
		if roles[Owner] {
			count++
		}
	}

	return count
}

func (a *IncidentAccess) directOwnerCount() int {
	count := 0

	for key, roles := range a.roles {
		if roles[Owner] && strings.HasPrefix(key, string(UserPrincipal)+":") {
			count++
		}
	}

	return count
}

func (a *IncidentAccess) addRole(p Principal, role Role) {
	key := principalKey(p)
	if a.roles[key] == nil {
		a.roles[key] = make(map[Role]bool)
	}

	a.roles[key][role] = true
}

func principalKey(p Principal) string { return string(p.Kind) + ":" + p.ID }

// parsePrincipalKey is the inverse of principalKey.
func parsePrincipalKey(key string) (PrincipalKind, string, bool) {
	kindStr, id, ok := strings.Cut(key, ":")
	if !ok {
		return "", "", false
	}

	return PrincipalKind(kindStr), id, true
}
func validMode(mode IncidentMode) bool { return mode == OpenOperational || mode == Restricted }
func validRole(role Role) bool {
	return role == Owner || role == Manager || role == Editor || role == Viewer
}

// maxSubjectLength is the longest subject or principal id, in bytes, that a command accepts.
// OIDC limits the sub claim to 255 ASCII characters. The access read model keeps these values
// in btree primary keys and indexes, which refuse an entry of a few kilobytes. The access
// projection halts on a refused insert, so such a value must never reach an event.
const maxSubjectLength = 256

// checkSubjectFormat rejects a subject or principal id that is too long, is not valid UTF-8 or
// contains a NUL or another control character. what names the value in the error.
func checkSubjectFormat(subject, what string) error {
	if len(subject) > maxSubjectLength {
		return fmt.Errorf("%w: %s must not exceed %d bytes", shared.ErrInvalidInput, what, maxSubjectLength)
	}

	if !utf8.ValidString(subject) || strings.ContainsFunc(subject, unicode.IsControl) {
		return fmt.Errorf("%w: %s must not contain control characters", shared.ErrInvalidInput, what)
	}

	return nil
}

func validatePrincipal(p Principal) error {
	switch p.Kind {
	case UserPrincipal, GroupPrincipal:
		if strings.TrimSpace(p.ID) == "" {
			return fmt.Errorf("%w: principal id must not be empty", shared.ErrInvalidInput)
		}
	case AllPrincipal:
		if p.ID != AllPrincipalID {
			return fmt.Errorf("%w: all principal must use id %q", shared.ErrInvalidInput, AllPrincipalID)
		}
	default:
		return fmt.Errorf("%w: invalid principal kind", shared.ErrInvalidInput)
	}

	return nil
}

// validateGrantPrincipal is validatePrincipal plus the format limits on the id. Only commands
// that add a grant use it: revoking a principal stays possible whatever id it already has.
func validateGrantPrincipal(p Principal) error {
	if err := validatePrincipal(p); err != nil {
		return err
	}

	return checkSubjectFormat(p.ID, "principal id")
}

func validatePrincipalRole(p Principal, role Role) error {
	if p.Kind == AllPrincipal && role != Viewer && role != Editor {
		return fmt.Errorf("%w: all principal only supports viewer and editor roles", shared.ErrInvalidInput)
	}

	return nil
}
func meta(actor string) map[string]any { return map[string]any{"actor": actor} }

type GlobalRole string

const (
	SystemAdmin GlobalRole = "system_admin"
	GroupAdmin  GlobalRole = "group_admin"
)

type (
	GlobalAccessInitialized struct{}
	GlobalRoleGranted       struct {
		Subject string     `json:"subject"`
		Role    GlobalRole `json:"role"`
	}
	GlobalRoleRevoked struct {
		Subject string     `json:"subject"`
		Role    GlobalRole `json:"role"`
	}
)

type GlobalAccess struct {
	root  eventsourcing.Root
	roles map[string]map[GlobalRole]bool
}

var GlobalAccessID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

// DefaultAccessTemplateID is the well-known stream ID for the default-access template.
// It is a name-based UUID (SHA-1, DNS namespace) so it is stable across restarts.
var DefaultAccessTemplateID = uuid.NewSHA1(uuid.NameSpaceDNS, []byte("sitrep.default-incident-access"))

func NewGlobalAccess() *GlobalAccess {
	a := &GlobalAccess{roles: make(map[string]map[GlobalRole]bool)}
	a.root.SetID(GlobalAccessID)
	eventsourcing.Register(a, GlobalAccessInitialized{}, GlobalRoleGranted{}, GlobalRoleRevoked{})

	return a
}
func (a *GlobalAccess) Root() *eventsourcing.Root                    { return &a.root }
func (a *GlobalAccess) AggregateType() string                        { return "GlobalAccess" }
func (a *GlobalAccess) HasRole(subject string, role GlobalRole) bool { return a.roles[subject][role] }

func (a *GlobalAccess) SubjectsWithRole(role GlobalRole) []string {
	subjects := make([]string, 0)

	for subject, roles := range a.roles {
		if roles[role] {
			subjects = append(subjects, subject)
		}
	}

	return subjects
}

func (a *GlobalAccess) Initialize(actor string, at time.Time) error {
	eventsourcing.TrackChange(a, GlobalAccessInitialized{}, at, meta(actor))
	return nil
}

func (a *GlobalAccess) GrantRole(subject string, role GlobalRole, actor string, at time.Time) error {
	if strings.TrimSpace(subject) == "" || (role != SystemAdmin && role != GroupAdmin) {
		return fmt.Errorf("%w: invalid global role grant", shared.ErrInvalidInput)
	}

	if err := checkSubjectFormat(subject, "global role subject"); err != nil {
		return err
	}

	if a.HasRole(subject, role) {
		return nil
	}

	eventsourcing.TrackChange(a, GlobalRoleGranted{Subject: subject, Role: role}, at, meta(actor))

	return nil
}

func (a *GlobalAccess) RevokeRole(subject string, role GlobalRole, actor string, at time.Time) error {
	if !a.HasRole(subject, role) {
		return nil
	}

	if role == SystemAdmin && a.systemAdminCount() == 1 {
		return fmt.Errorf("%w: cannot revoke last system admin", shared.ErrForbidden)
	}

	eventsourcing.TrackChange(a, GlobalRoleRevoked{Subject: subject, Role: role}, at, meta(actor))

	return nil
}

func (a *GlobalAccess) Transition(e eventsourcing.Event) error {
	switch d := e.Data.(type) {
	case GlobalAccessInitialized:
	case GlobalRoleGranted:
		if a.roles[d.Subject] == nil {
			a.roles[d.Subject] = make(map[GlobalRole]bool)
		}

		a.roles[d.Subject][d.Role] = true
	case GlobalRoleRevoked:
		delete(a.roles[d.Subject], d.Role)
	default:
		return fmt.Errorf("access.Transition: unhandled event type %T", e.Data)
	}

	return nil
}

func (a *GlobalAccess) systemAdminCount() int {
	count := 0

	for _, roles := range a.roles {
		if roles[SystemAdmin] {
			count++
		}
	}

	return count
}
