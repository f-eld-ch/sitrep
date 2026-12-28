package graphql

//go:generate go run github.com/99designs/gqlgen generate

import (
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

// Resolver is the root dependency-injection container for all GraphQL resolvers.
// It holds inbound port interfaces (services) for the write path and the outbound
// Queries port for the read path. Never concrete service types or adapters.
type Resolver struct {
	Incidents             inbound.IncidentService
	Messages              inbound.MessageService
	Layers                inbound.LayerService
	Features              inbound.FeatureService
	Access                inbound.AccessService
	Schadenplaetze        inbound.SchadenplatzService
	Resources             inbound.ResourceService
	Timeline              inbound.TimelineService
	Imports               inbound.ImportService
	Tours                 inbound.TourService
	AccessQueries         outbound.AccessQueries
	IncidentAccessChecker outbound.IncidentAccessChecker
	GlobalAccessChecker   outbound.GlobalAccessChecker
	Queries               outbound.Queries
}
