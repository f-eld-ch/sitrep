package conformance_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/conformance"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem"
	inmemproj "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem/projection"
	inmemqueries "github.com/f-eld-ch/sitrep/internal/adapter/outbound/queries/inmem"
	inmemtour "github.com/f-eld-ch/sitrep/internal/adapter/outbound/tour/inmem"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

func TestConformance_Inmem(t *testing.T) {
	conformance.Run(t, inmemFactory)
}

func inmemFactory(t *testing.T) *conformance.Backend {
	t.Helper()

	store := inmem.NewEventStore()
	transactor := inmem.NewTransactor()
	notifier := inmem.NewNotifier()
	lock := inmem.NewProjectorLock()

	incidentH := inmemproj.NewIncidentHandler()
	divisionH := inmemproj.NewIncidentDivisionHandler()
	messageH := inmemproj.NewMessageHandler()
	layerH := inmemproj.NewLayerFeaturesHandler()
	accessH := inmemproj.NewAccessHandler()
	spH := inmemproj.NewSchadenplatzHandler()
	resourceH := inmemproj.NewResourceHandler()

	handlers := []inmemproj.Handler{incidentH, divisionH, messageH, layerH, accessH, spH, resourceH}
	projector := inmemproj.NewProjector(store, handlers)

	incidentAccess := inmem.NewIncidentAccessChecker(accessH)
	globalAccess := inmem.NewGlobalAccessChecker(accessH)

	// No access checker: canRead always returns true, so tests don't need an actor in ctx.
	queries := inmemqueries.NewQueries(incidentH, divisionH, messageH, layerH, spH, resourceH)
	accessQueries := inmemqueries.NewAccessQueries(accessH)

	return &conformance.Backend{
		Store:          store,
		Transfer:       store,
		Counter:        inmem.NewMessageCounter(),
		Transactor:     transactor,
		Notifier:       notifier,
		Queries:        queries,
		AccessQueries:  accessQueries,
		IncidentAccess: incidentAccess,
		GlobalAccess:   globalAccess,
		Lock:           lock,
		Tours:          inmemtour.NewRepository(),

		Project: func(ctx context.Context) error {
			return projector.CatchUp(ctx)
		},
		ResetProjections: func(ctx context.Context) error {
			return projector.Reset(ctx)
		},
		ApplyEvent: func(ctx context.Context, handlerName string, e eventsourcing.Event) error {
			for _, h := range handlers {
				if h.Name() == handlerName {
					return h.Apply(ctx, e)
				}
			}

			return fmt.Errorf("no handler named %q", handlerName)
		},
	}
}
