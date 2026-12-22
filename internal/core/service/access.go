package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

type AccessService struct {
	tx              outbound.Transactor
	incRepo         outbound.IncidentAccessRepository
	groupRepo       outbound.AccessGroupRepository
	globalRepo      outbound.GlobalAccessRepository
	incidentChecker outbound.IncidentAccessChecker
	globalChecker   outbound.GlobalAccessChecker
	guard           outbound.AccessGuard
	clock           outbound.Clock
	ids             outbound.IDs
	notifier        outbound.EventNotifier
}

func NewAccessService(
	tx outbound.Transactor,
	incRepo outbound.IncidentAccessRepository,
	groupRepo outbound.AccessGroupRepository,
	globalRepo outbound.GlobalAccessRepository,
	incidentChecker outbound.IncidentAccessChecker,
	globalChecker outbound.GlobalAccessChecker,
	guard outbound.AccessGuard,
	clock outbound.Clock,
	ids outbound.IDs,
	notifier outbound.EventNotifier,
) *AccessService {
	return &AccessService{
		tx:              tx,
		incRepo:         incRepo,
		groupRepo:       groupRepo,
		globalRepo:      globalRepo,
		incidentChecker: incidentChecker,
		globalChecker:   globalChecker,
		guard:           guard,
		clock:           clock,
		ids:             ids,
		notifier:        notifier,
	}
}

func (s *AccessService) GrantIncidentRole(
	ctx context.Context,
	incidentID shared.IncidentID,
	principal access.Principal,
	role access.Role,
	actor identity.Actor,
) error {
	return s.changeIncident(ctx, incidentID, func(a *access.IncidentAccess, at time.Time) error {
		if err := requireIncidentAccess(
			ctx,
			s.incidentChecker,
			actor,
			incidentID,
			access.IncidentManageAccess,
		); err != nil {
			return err
		}

		// Allow claiming an ownerless open incident; otherwise a role that carries a policy-gated
		// action may only be handed out by someone who holds that action themselves: Owner by an
		// owner (directly or via group), Manager by an owner or manager. On an open incident
		// manage_access is open to everyone, so without this anybody could grant themselves a
		// role that holds delete or export.
		if gate, gated := gatedAction(role); gated && a.HasAnyOwner() {
			if err := requireIncidentAccess(ctx, s.incidentChecker, actor, incidentID, gate); err != nil {
				return err
			}
		}

		// Granting any role to a principal that holds Owner replaces, and so takes away, that
		// ownership: that needs the same right as RevokeIncidentRole on Owner.
		if a.HasRole(principal, access.Owner) {
			if err := requireIncidentAccess(
				ctx,
				s.incidentChecker,
				actor,
				incidentID,
				access.IncidentDelete,
			); err != nil {
				return err
			}
		}

		if principal.Kind == access.GroupPrincipal && s.groupRepo != nil {
			groupID, err := uuid.Parse(principal.ID)
			if err != nil {
				return shared.ErrInvalidInput
			}

			group, err := s.groupRepo.Load(ctx, groupID)
			if err != nil {
				return err
			}

			if group.IsArchived() {
				return shared.ErrInvalidInput
			}
		}

		return a.GrantRole(principal, role, actor.Sub, at)
	})
}

// gatedAction returns the policy-gated action that an actor must hold in order to grant role on an
// incident that has an owner, and false for the roles that need nothing beyond manage_access. The
// action is the one that sets the role apart from the role below it: delete for Owner, export for
// Manager. The access checker keeps both gated on open incidents, so holding it proves an explicit
// owner or manager role there.
func gatedAction(role access.Role) (access.Action, bool) {
	switch role {
	case access.Owner:
		return access.IncidentDelete, true
	case access.Manager:
		return access.IncidentExport, true
	case access.Editor, access.Viewer:
		return "", false
	default:
		return "", false
	}
}

func (s *AccessService) RevokeIncidentRole(
	ctx context.Context,
	incidentID shared.IncidentID,
	principal access.Principal,
	role access.Role,
	actor identity.Actor,
) error {
	return s.changeIncident(ctx, incidentID, func(a *access.IncidentAccess, at time.Time) error {
		if err := requireIncidentAccess(
			ctx,
			s.incidentChecker,
			actor,
			incidentID,
			access.IncidentManageAccess,
		); err != nil {
			return err
		}

		if role == access.Owner {
			isOwner, err := s.incidentChecker.Can(ctx, actor.Sub, incidentID, access.IncidentDelete)
			if err != nil {
				return err
			}

			if !isOwner {
				return shared.ErrForbidden
			}
		}

		return a.RevokeRole(principal, role, actor.Sub, at)
	})
}

func (s *AccessService) ChangeIncidentAccessMode(
	ctx context.Context,
	incidentID shared.IncidentID,
	mode access.IncidentMode,
	actor identity.Actor,
) (access.IncidentMode, error) {
	var resultMode access.IncidentMode

	err := s.changeIncident(ctx, incidentID, func(a *access.IncidentAccess, at time.Time) error {
		if err := requireIncidentAccess(
			ctx,
			s.incidentChecker,
			actor,
			incidentID,
			access.IncidentManageAccess,
		); err != nil {
			// Exception: an open incident nobody owns (not even a group) may be claimed by
			// restricting it.
			if a.Mode() != access.OpenOperational || mode != access.Restricted || a.HasAnyOwner() {
				return err
			}
		}

		if err := a.ChangeAccessMode(mode, actor.Sub, at); err != nil {
			return err
		}

		resultMode = a.Mode()

		return nil
	})

	return resultMode, err
}

func (s *AccessService) CreateAccessGroup(
	ctx context.Context,
	name, description string,
	actor identity.Actor,
) (uuid.UUID, error) {
	if err := s.requireGlobal(ctx, actor, access.GroupManage); err != nil {
		return uuid.Nil, err
	}

	id := s.ids.New()
	at := s.clock.Now()

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		group := access.NewAccessGroup(id)
		if err := group.Create(name, description, actor.Sub, at); err != nil {
			return err
		}

		_, err := s.groupRepo.Save(ctx, group)

		return err
	})
	if err == nil {
		_ = s.notifier.Notify(ctx)
	}

	return id, err
}

func (s *AccessService) RenameAccessGroup(
	ctx context.Context,
	groupID uuid.UUID,
	name string,
	actor identity.Actor,
) error {
	return s.changeGroup(
		ctx,
		groupID,
		actor,
		func(g *access.AccessGroup, at time.Time) error { return g.Rename(name, actor.Sub, at) },
	)
}

func (s *AccessService) UpdateAccessGroupDescription(
	ctx context.Context,
	groupID uuid.UUID,
	description string,
	actor identity.Actor,
) error {
	return s.changeGroup(
		ctx,
		groupID,
		actor,
		func(g *access.AccessGroup, at time.Time) error {
			return g.UpdateDescription(description, actor.Sub, at)
		},
	)
}

func (s *AccessService) ArchiveAccessGroup(ctx context.Context, groupID uuid.UUID, actor identity.Actor) error {
	return s.changeGroup(
		ctx,
		groupID,
		actor,
		func(g *access.AccessGroup, at time.Time) error { return g.Archive(actor.Sub, at) },
	)
}

func (s *AccessService) AddGroupMember(
	ctx context.Context,
	groupID uuid.UUID,
	subject string,
	actor identity.Actor,
) error {
	return s.changeGroup(
		ctx,
		groupID,
		actor,
		func(g *access.AccessGroup, at time.Time) error { return g.AddMember(subject, actor.Sub, at) },
	)
}

func (s *AccessService) RemoveGroupMember(
	ctx context.Context,
	groupID uuid.UUID,
	subject string,
	actor identity.Actor,
) error {
	return s.changeGroup(
		ctx,
		groupID,
		actor,
		func(g *access.AccessGroup, at time.Time) error { return g.RemoveMember(subject, actor.Sub, at) },
	)
}

func (s *AccessService) GrantGlobalRole(
	ctx context.Context,
	subject string,
	role access.GlobalRole,
	actor identity.Actor,
) error {
	if err := s.requireGlobal(ctx, actor, access.SystemAdminManage); err != nil {
		return err
	}

	return s.changeGlobal(
		ctx,
		actor,
		func(g *access.GlobalAccess, at time.Time) error { return g.GrantRole(subject, role, actor.Sub, at) },
	)
}

func (s *AccessService) RevokeGlobalRole(
	ctx context.Context,
	subject string,
	role access.GlobalRole,
	actor identity.Actor,
) error {
	if err := s.requireGlobal(ctx, actor, access.SystemAdminManage); err != nil {
		return err
	}

	return s.changeGlobal(
		ctx,
		actor,
		func(g *access.GlobalAccess, at time.Time) error { return g.RevokeRole(subject, role, actor.Sub, at) },
	)
}

func (s *AccessService) BootstrapFirstSystemAdmin(ctx context.Context, subject string, actor identity.Actor) error {
	return s.changeGlobal(ctx, actor, func(g *access.GlobalAccess, at time.Time) error {
		if len(g.SubjectsWithRole(access.SystemAdmin)) > 0 {
			return nil
		}

		return g.GrantRole(subject, access.SystemAdmin, "system:bootstrap", at)
	})
}

func (s *AccessService) changeIncident(
	ctx context.Context,
	id shared.IncidentID,
	fn func(*access.IncidentAccess, time.Time) error,
) error {
	// The default-access template is an access stream like any other, but it is not an incident.
	// Only the default-access commands, which need system_admin.manage, may change it. Letting it
	// through here would hand the template to the incident permission check, and that check lets
	// everybody in while the template is open_operational.
	if uuid.UUID(id) == access.DefaultAccessTemplateID {
		return shared.ErrNotFound
	}

	at := s.clock.Now()

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		a, err := s.incRepo.Load(ctx, id)
		if err != nil {
			return err
		}

		if s.guard != nil {
			release, err := s.guard.LockForUpdate(ctx)
			if err != nil {
				return err
			}
			defer release()
		}

		if err := fn(a, at); err != nil {
			return err
		}

		_, err = s.incRepo.Save(ctx, a)

		return err
	})
	if err == nil {
		_ = s.notifier.Notify(ctx)
	}

	return err
}

func (s *AccessService) changeGroup(
	ctx context.Context,
	id uuid.UUID,
	actor identity.Actor,
	fn func(*access.AccessGroup, time.Time) error,
) error {
	if err := s.requireGlobal(ctx, actor, access.GroupManage); err != nil {
		return err
	}

	at := s.clock.Now()

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if s.guard != nil {
			release, err := s.guard.LockForUpdate(ctx)
			if err != nil {
				return err
			}
			defer release()
		}

		g, err := s.groupRepo.Load(ctx, id)
		if err != nil {
			return err
		}

		if err := fn(g, at); err != nil {
			return err
		}

		_, err = s.groupRepo.Save(ctx, g)

		return err
	})
	if err == nil {
		_ = s.notifier.Notify(ctx)
	}

	return err
}

func (s *AccessService) changeGlobal(
	ctx context.Context,
	actor identity.Actor,
	fn func(*access.GlobalAccess, time.Time) error,
) error {
	at := s.clock.Now()

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		g, err := s.globalRepo.Load(ctx)
		if err != nil {
			if !errors.Is(err, shared.ErrNotFound) {
				return err
			}

			g = access.NewGlobalAccess()
			if err := g.Initialize(actor.Sub, at); err != nil {
				return err
			}
		}

		if err := fn(g, at); err != nil {
			return err
		}

		_, err = s.globalRepo.Save(ctx, g)

		return err
	})
	if err == nil {
		_ = s.notifier.Notify(ctx)
	}

	return err
}

func (s *AccessService) requireGlobal(ctx context.Context, actor identity.Actor, action access.GlobalAction) error {
	if s.globalChecker == nil {
		return nil
	}

	ok, err := s.globalChecker.Can(ctx, actor.Sub, action)
	if err != nil {
		return err
	}

	if !ok {
		return fmt.Errorf("%w: global action %s", shared.ErrForbidden, action)
	}

	return nil
}

func (s *AccessService) InitializeDefaultAccess(
	ctx context.Context,
	mode access.IncidentMode,
	grants []access.Grant,
	actor identity.Actor,
) (inbound.DefaultAccessResult, error) {
	if err := s.requireGlobal(ctx, actor, access.SystemAdminManage); err != nil {
		return inbound.DefaultAccessResult{}, err
	}

	return s.changeDefaultAccess(ctx, actor, func(a *access.IncidentAccess, at time.Time) error {
		if err := a.ChangeAccessMode(mode, actor.Sub, at); err != nil {
			return err
		}

		for _, g := range grants {
			if err := a.GrantRole(g.Principal, g.Role, actor.Sub, at); err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *AccessService) SetDefaultAccessMode(
	ctx context.Context,
	mode access.IncidentMode,
	actor identity.Actor,
) (inbound.DefaultAccessResult, error) {
	if err := s.requireGlobal(ctx, actor, access.SystemAdminManage); err != nil {
		return inbound.DefaultAccessResult{}, err
	}

	return s.changeDefaultAccess(ctx, actor, func(a *access.IncidentAccess, at time.Time) error {
		return a.ChangeAccessMode(mode, actor.Sub, at)
	})
}

func (s *AccessService) GrantDefaultRole(
	ctx context.Context,
	principal access.Principal,
	role access.Role,
	actor identity.Actor,
) (inbound.DefaultAccessResult, error) {
	if err := s.requireGlobal(ctx, actor, access.SystemAdminManage); err != nil {
		return inbound.DefaultAccessResult{}, err
	}

	return s.changeDefaultAccess(ctx, actor, func(a *access.IncidentAccess, at time.Time) error {
		return a.GrantRole(principal, role, actor.Sub, at)
	})
}

func (s *AccessService) RevokeDefaultRole(
	ctx context.Context,
	principal access.Principal,
	role access.Role,
	actor identity.Actor,
) (inbound.DefaultAccessResult, error) {
	if err := s.requireGlobal(ctx, actor, access.SystemAdminManage); err != nil {
		return inbound.DefaultAccessResult{}, err
	}

	return s.changeDefaultAccess(ctx, actor, func(a *access.IncidentAccess, at time.Time) error {
		return a.RevokeRole(principal, role, actor.Sub, at)
	})
}

// changeDefaultAccess loads (or initializes) the default-access template, applies fn,
// saves it, and returns the resulting state. It mirrors changeGlobal's load-or-init pattern.
func (s *AccessService) changeDefaultAccess(
	ctx context.Context,
	actor identity.Actor,
	fn func(*access.IncidentAccess, time.Time) error,
) (inbound.DefaultAccessResult, error) {
	at := s.clock.Now()
	templateID := shared.IncidentID(access.DefaultAccessTemplateID)

	var result inbound.DefaultAccessResult

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		a, err := s.incRepo.Load(ctx, templateID)
		if err != nil {
			if !errors.Is(err, shared.ErrNotFound) {
				return err
			}

			// Template does not exist yet — initialize it with Restricted mode (safe default).
			a = access.NewIncidentAccess(templateID)
			if err := a.InitializeTemplate(access.Restricted, actor.Sub, at); err != nil {
				return err
			}
		}

		if s.guard != nil {
			release, err := s.guard.LockForUpdate(ctx)
			if err != nil {
				return err
			}
			defer release()
		}

		if err := fn(a, at); err != nil {
			return err
		}

		if _, err = s.incRepo.Save(ctx, a); err != nil {
			return err
		}

		result = inbound.DefaultAccessResult{
			Mode:   a.Mode(),
			Grants: a.Grants(),
		}

		return nil
	})
	if err == nil {
		_ = s.notifier.Notify(ctx)
	}

	return result, err
}

var _ inbound.AccessService = (*AccessService)(nil)
