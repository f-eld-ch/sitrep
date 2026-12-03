package graphql

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/adapter/inbound/graphql/model"
	"github.com/f-eld-ch/sitrep/internal/adapter/inbound/graphql/scalar"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/kpi"
	"github.com/f-eld-ch/sitrep/internal/core/domain/resource"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

// ──────────────────────────────────────────────────────────────────────────────
// Incident mapping
// ──────────────────────────────────────────────────────────────────────────────

// incidentResultToModel builds an Incident response directly from a CreateIncidentResult,
// avoiding a read-your-writes race with the projector.
func incidentResultToModel(r inbound.CreateIncidentResult) *model.Incident {
	inc := &model.Incident{
		ID:        r.IncidentID.String(),
		Name:      r.Name,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.CreatedAt,
		IsClosed:  false,
	}
	if r.ParentID != nil {
		parentID := r.ParentID.String()
		inc.ParentID = &parentID
	}

	if r.Location != nil {
		inc.Location = &model.Location{Name: r.Location.Name}
	}

	for _, d := range r.Divisions {
		inc.Divisions = append(inc.Divisions, &model.Division{
			ID:          d.ID.String(),
			Name:        d.Name,
			Description: d.Description,
			Kind:        divisionKindToModel(d.Kind),
		})
	}

	if inc.Divisions == nil {
		inc.Divisions = []*model.Division{}
	}

	return inc
}

// incidentStateToModel builds an Incident response from an IncidentState DTO
// returned by a service command — no projection read required.
func incidentStateToModel(s inbound.IncidentState) *model.Incident {
	inc := &model.Incident{
		ID:        s.ID.String(),
		Name:      s.Name,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
		IsClosed:  s.IsClosed,
		ClosedAt:  s.ClosedAt,
	}
	if s.ParentID != nil {
		parentID := s.ParentID.String()
		inc.ParentID = &parentID
	}

	if s.Location != nil {
		inc.Location = &model.Location{Name: s.Location.Name}
	}

	for _, d := range s.Divisions {
		inc.Divisions = append(inc.Divisions, &model.Division{
			ID:          d.ID.String(),
			Name:        d.Name,
			Description: d.Description,
			Kind:        divisionKindToModel(d.Kind),
		})
	}

	if inc.Divisions == nil {
		inc.Divisions = []*model.Division{}
	}

	return inc
}

// messageStateToModel builds a Message response from a MessageState DTO
// returned by a service command — no projection read required.
func messageStateToModel(s inbound.MessageState) *model.Message {
	linkedIDs := make([]string, len(s.LinkedResourceIDs))
	for i, id := range s.LinkedResourceIDs {
		linkedIDs[i] = id.String()
	}

	var author *string
	if s.AuthorSub != "" {
		author = &s.AuthorSub
	}

	msg := &model.Message{
		ID:                s.ID.String(),
		Number:            s.Number,
		Content:           s.Content,
		Sender:            s.Sender,
		SenderDetail:      s.SenderDetail,
		Receiver:          s.Receiver,
		ReceiverDetail:    s.ReceiverDetail,
		Medium:            mapMedium(string(s.Medium)),
		Time:              s.Time,
		CreatedAt:         s.CreatedAt,
		UpdatedAt:         s.UpdatedAt,
		Triage:            mapTriageStatus(string(s.Triage)),
		Priority:          mapPriorityStatus(string(s.Priority)),
		Divisions:         []*model.Division{},
		Attachments:       []*model.Attachment{},
		Acknowledgements:  []*model.DivisionAcknowledgement{},
		LinkedResourceIds: linkedIDs,
		Author:            author,
	}

	return msg
}

func attachmentRMToModel(r *outbound.AttachmentRM) *model.Attachment {
	return &model.Attachment{
		ID:          r.ID.String(),
		Filename:    r.Filename,
		ContentType: r.ContentType,
		Size:        int(r.Size),
		CreatedAt:   r.CreatedAt,
		UploadedBy:  r.UploaderSub,
		URL:         "/api/v2/attachments/" + r.ID.String(),
	}
}

func incidentRMToModel(r *outbound.IncidentRM) *model.Incident {
	inc := &model.Incident{
		ID:        r.ID.String(),
		Name:      r.Name,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
		ClosedAt:  r.ClosedAt,
		IsClosed:  r.IsClosed,
		HasReview: r.HasReview,
	}
	if r.ParentID != nil {
		parentID := r.ParentID.String()
		inc.ParentID = &parentID
	}

	if r.Location != nil {
		inc.Location = locationRMToModel(r.Location)
	}

	for _, d := range r.Divisions {
		if d.RemovedAt == nil {
			inc.Divisions = append(inc.Divisions, divisionRMToModel(d))
		}
	}

	if inc.Divisions == nil {
		inc.Divisions = []*model.Division{}
	}

	return inc
}

func locationRMToModel(r *outbound.LocationRM) *model.Location {
	loc := &model.Location{Name: r.Name}
	if r.Coordinates != nil {
		loc.Coordinates = scalar.JSONMap{"coordinates": []any{r.Coordinates[0], r.Coordinates[1]}}
	}

	return loc
}

func divisionRMToModel(r *outbound.DivisionRM) *model.Division {
	return &model.Division{
		ID:          r.ID.String(),
		Name:        r.Name,
		Description: r.Description,
		Kind:        divisionKindToModel(shared.DivisionKind(r.Kind)),
	}
}

func divisionToModel(d incident.Division) *model.Division {
	return &model.Division{
		ID:          d.ID.String(),
		Name:        d.Name,
		Description: d.Description,
		Kind:        divisionKindToModel(d.Kind),
	}
}

func divisionKindToModel(k shared.DivisionKind) model.DivisionKind {
	if k == shared.DivisionKindMessageMap {
		return model.DivisionKindMessageMap
	}

	return model.DivisionKindStandard
}

func layerKindToModel(k shared.LayerKind) model.LayerKind {
	if k == shared.LayerKindMessageMap {
		return model.LayerKindMessageMap
	}

	return model.LayerKindStandard
}

// ──────────────────────────────────────────────────────────────────────────────
// Message mapping
// ──────────────────────────────────────────────────────────────────────────────

func messageRMToModel(r *outbound.MessageRM, divsByID map[uuid.UUID]*outbound.DivisionRM) *model.Message {
	var author *string
	if r.AuthorSub != "" {
		author = &r.AuthorSub
	}

	msg := &model.Message{
		ID:             r.ID.String(),
		Number:         r.Number,
		Content:        r.Content,
		Sender:         r.Sender,
		SenderDetail:   r.SenderDetail,
		Receiver:       r.Receiver,
		ReceiverDetail: r.ReceiverDetail,
		Medium:         mapMedium(r.Medium),
		Time:           r.Time,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
		Triage:         mapTriageStatus(r.Triage),
		Priority:       mapPriorityStatus(r.Priority),
		Author:         author,
	}
	for _, divID := range r.DivisionIDs {
		if d, ok := divsByID[divID]; ok {
			msg.Divisions = append(msg.Divisions, divisionRMToModel(d))
		}
	}

	if msg.Divisions == nil {
		msg.Divisions = []*model.Division{}
	}

	msg.Acknowledgements = []*model.DivisionAcknowledgement{}

	for _, a := range r.Acknowledgements {
		if d, ok := divsByID[a.DivisionID]; ok {
			msg.Acknowledgements = append(msg.Acknowledgements, &model.DivisionAcknowledgement{
				Division:       divisionRMToModel(d),
				AcknowledgedAt: a.At,
				AcknowledgedBy: a.By,
			})
		}
	}

	linkedIDs := make([]string, len(r.LinkedResourceIDs))
	for i, id := range r.LinkedResourceIDs {
		linkedIDs[i] = id.String()
	}

	msg.LinkedResourceIds = linkedIDs
	msg.Attachments = []*model.Attachment{}

	return msg
}

// ──────────────────────────────────────────────────────────────────────────────
// Layer + Feature mapping
// ──────────────────────────────────────────────────────────────────────────────

func layerRMToModel(r *outbound.LayerRM) (*model.Layer, error) {
	layer := &model.Layer{
		ID:                 r.ID.String(),
		SourceIncidentID:   r.SourceIncidentID.String(),
		SourceIncidentName: r.SourceIncidentName,
		Name:               r.Name,
		Kind:               layerKindToModel(shared.LayerKind(r.Kind)),
		Revision:           r.Revision,
	}

	features, err := featuresFromGeoJSON(r.GeoJSON)
	if err != nil {
		return nil, fmt.Errorf("layer %s: %w", r.ID, err)
	}

	layer.Features = features

	return layer, nil
}

// featuresFromGeoJSON extracts Feature objects from a GeoJSON FeatureCollection blob.
func featuresFromGeoJSON(raw jsontext.Value) ([]*model.Feature, error) {
	if len(raw) == 0 {
		return []*model.Feature{}, nil
	}

	var fc struct {
		Features []struct {
			ID         string         `json:"id"`
			Geometry   jsontext.Value `json:"geometry"`
			Properties jsontext.Value `json:"properties"`
		} `json:"features"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, err
	}

	out := make([]*model.Feature, 0, len(fc.Features))
	for _, f := range fc.Features {
		feat := &model.Feature{ID: f.ID}
		if len(f.Geometry) > 0 && string(f.Geometry) != "null" {
			var g scalar.JSONMap
			if err := json.Unmarshal(f.Geometry, &g); err != nil {
				return nil, err
			}

			feat.Geometry = g
		}

		if len(f.Properties) > 0 && string(f.Properties) != "null" {
			var p scalar.JSONMap
			if err := json.Unmarshal(f.Properties, &p); err != nil {
				return nil, err
			}

			feat.Properties = p
		}

		out = append(out, feat)
	}

	return out, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Enum mapping — total; unknown values return the zero/default
// ──────────────────────────────────────────────────────────────────────────────

func mapMedium(s string) model.Medium {
	switch shared.Medium(s) {
	case shared.MediumRadio:
		return model.MediumRadio
	case shared.MediumPhone:
		return model.MediumPhone
	case shared.MediumEmail:
		return model.MediumEmail
	case shared.MediumOther:
		return model.MediumOther
	default:
		return model.MediumOther
	}
}

func mapTriageStatus(s string) model.TriageStatus {
	switch shared.TriageStatus(s) {
	case shared.TriageDone:
		return model.TriageStatusDone
	case shared.TriageMoreInfo:
		return model.TriageStatusMoreinfo
	case shared.TriageReset:
		return model.TriageStatusReset
	case shared.TriagePending:
		return model.TriageStatusPending
	default:
		return model.TriageStatusPending
	}
}

func mapPriorityStatus(s string) model.PriorityStatus {
	switch shared.PriorityStatus(s) {
	case shared.PriorityHigh:
		return model.PriorityStatusHigh
	case shared.PriorityNormal:
		return model.PriorityStatusNormal
	default:
		return model.PriorityStatusNormal
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Input conversion
// ──────────────────────────────────────────────────────────────────────────────

func modelMediumToDomain(m model.Medium) (shared.Medium, error) {
	switch m {
	case model.MediumRadio:
		return shared.MediumRadio, nil
	case model.MediumPhone:
		return shared.MediumPhone, nil
	case model.MediumEmail:
		return shared.MediumEmail, nil
	case model.MediumOther:
		return shared.MediumOther, nil
	}

	return "", fmt.Errorf("unknown medium %q", m)
}

func modelTriageToDomain(t model.TriageStatus) (shared.TriageStatus, error) {
	switch t {
	case model.TriageStatusPending:
		return shared.TriagePending, nil
	case model.TriageStatusDone:
		return shared.TriageDone, nil
	case model.TriageStatusMoreinfo:
		return shared.TriageMoreInfo, nil
	case model.TriageStatusReset:
		return shared.TriageReset, nil
	}

	return "", fmt.Errorf("unknown triage status %q", t)
}

func modelPriorityToDomain(p model.PriorityStatus) (shared.PriorityStatus, error) {
	switch p {
	case model.PriorityStatusNormal:
		return shared.PriorityNormal, nil
	case model.PriorityStatusHigh:
		return shared.PriorityHigh, nil
	}

	return "", fmt.Errorf("unknown priority %q", p)
}

// ──────────────────────────────────────────────────────────────────────────────
// Schadenplatz mapping
// ──────────────────────────────────────────────────────────────────────────────

func schadenplatzRMToModel(r *outbound.SchadenplatzRM) *model.Schadenplatz {
	sp := &model.Schadenplatz{
		ID:         r.ID.String(),
		IncidentID: r.IncidentID.String(),
		Name:       r.Name,
		IsDefault:  r.IsDefault,
		Casualties: &model.Casualties{
			Vermisste:       r.Casualties.Vermisste,
			Tote:            r.Casualties.Tote,
			Verletzte:       r.Casualties.Verletzte,
			Obdachlose:      r.Casualties.Obdachlose,
			Eingeschlossene: r.Casualties.Eingeschlossene,
		},
		IsMerged: r.IsMerged,
	}

	if len(r.GeoJSON) > 0 {
		gj := string(r.GeoJSON)
		sp.GeoJSON = &gj
	}

	if r.MergedInto != nil {
		mid := r.MergedInto.String()
		sp.MergedInto = &mid
	}

	return sp
}

func schadenplatzStateToModel(s inbound.SchadenplatzState) *model.Schadenplatz {
	sp := &model.Schadenplatz{
		ID:         s.ID.String(),
		IncidentID: s.IncidentID.String(),
		Name:       s.Name,
		IsDefault:  s.IsDefault,
		Casualties: &model.Casualties{
			Vermisste:       s.Casualties.Vermisste,
			Tote:            s.Casualties.Tote,
			Verletzte:       s.Casualties.Verletzte,
			Obdachlose:      s.Casualties.Obdachlose,
			Eingeschlossene: s.Casualties.Eingeschlossene,
		},
		IsMerged: s.IsMerged,
	}

	if len(s.GeoJSON) > 0 {
		gj := string(s.GeoJSON)
		sp.GeoJSON = &gj
	}

	if s.MergedInto != nil {
		mid := s.MergedInto.String()
		sp.MergedInto = &mid
	}

	return sp
}

// ──────────────────────────────────────────────────────────────────────────────
// Resource mapping
// ──────────────────────────────────────────────────────────────────────────────

func resourceRMToModel(r *outbound.ResourceRM) *model.Resource {
	res := &model.Resource{
		ID:             r.ID.String(),
		IncidentID:     r.IncidentID.String(),
		SchadenplatzID: r.SchadenplatzID.String(),
		Formation:      mapResourceFormation(r.Formation),
		Name:           r.Name,
		Size:           mapResourceUnitSize(r.Size),
		PersonnelCount: r.PersonnelCount,
		Hauptaufgabe:   r.Hauptaufgabe,
		Status:         mapResourceStatus(r.Status),
		StatusAt:       r.StatusAt,
		AlertedAt:      r.AlertedAt,
		ReadyAt:        r.ReadyAt,
		DeployedAt:     r.DeployedAt,
		StoodDownAt:    r.StoodDownAt,
		RelievedAt:     r.RelievedAt,
		EinsatzBeginn:  r.EinsatzBeginn,
		EinsatzEnde:    r.EinsatzEnde,
	}

	if r.ContactMedium != nil {
		res.Contact = &model.ResourceContact{
			Medium: mapContactMedium(*r.ContactMedium),
			Detail: func() string {
				if r.ContactDetail != nil {
					return *r.ContactDetail
				}

				return ""
			}(),
		}
	}

	if r.HomeLocationName != nil {
		res.HomeLocation = &model.ResourceHomeLocation{
			Name: *r.HomeLocationName,
			Lat:  r.HomeLocationLat,
			Lng:  r.HomeLocationLng,
		}
	}

	if r.DeploymentLocation != nil {
		res.DeploymentLocation = &model.DeploymentLocation{
			Lat:   r.DeploymentLocation.Lat,
			Lng:   r.DeploymentLocation.Lng,
			Label: r.DeploymentLocation.Label,
		}
	}

	if r.PredecessorID != nil {
		s := r.PredecessorID.String()
		res.PredecessorID = &s
	}

	if r.SuccessorID != nil {
		s := r.SuccessorID.String()
		res.SuccessorID = &s
	}

	if r.SourceMessageID != nil {
		s := r.SourceMessageID.String()
		res.SourceMessageID = &s
	}

	res.DeploymentHistory = make([]*model.ResourceDeploymentPeriod, len(r.DeploymentHistory))
	for i, period := range r.DeploymentHistory {
		res.DeploymentHistory[i] = &model.ResourceDeploymentPeriod{
			StartedAt:        period.StartedAt,
			EndedAt:          period.EndedAt,
			SchadenplatzID:   period.SchadenplatzID.String(),
			Formation:        mapResourceFormation(period.Formation),
			Name:             period.Name,
			HomeLocationName: period.HomeLocationName,
			DeploymentLabel:  period.DeploymentLabel,
			Hauptaufgabe:     period.Hauptaufgabe,
			PersonnelCount:   period.PersonnelCount,
		}
	}

	return res
}

func resourceStateToModel(s inbound.ResourceState) *model.Resource {
	res := &model.Resource{
		ID:             s.ID.String(),
		IncidentID:     s.IncidentID.String(),
		SchadenplatzID: s.SchadenplatzID.String(),
		Formation:      mapResourceFormation(string(s.Formation)),
		Name:           s.Name,
		Size:           mapResourceUnitSize(string(s.Size)),
		PersonnelCount: s.PersonnelCount,
		Hauptaufgabe:   s.Hauptaufgabe,
		Status:         mapResourceStatus(string(s.Status)),
		StatusAt:       s.StatusAt,
		AlertedAt:      s.AlertedAt,
		ReadyAt:        s.ReadyAt,
		DeployedAt:     s.DeployedAt,
		StoodDownAt:    s.StoodDownAt,
		RelievedAt:     s.RelievedAt,
		EinsatzBeginn:  s.EinsatzBeginn,
		EinsatzEnde:    s.EinsatzEnde,
	}

	if s.Contact != nil {
		res.Contact = &model.ResourceContact{
			Medium: mapContactMedium(string(s.Contact.Medium)),
			Detail: s.Contact.Detail,
		}
	}

	if s.HomeLocation != nil {
		hl := &model.ResourceHomeLocation{Name: s.HomeLocation.Name}
		if s.HomeLocation.Coordinates != nil {
			lat := s.HomeLocation.Coordinates[0]
			lng := s.HomeLocation.Coordinates[1]
			hl.Lat = &lat
			hl.Lng = &lng
		}

		res.HomeLocation = hl
	}

	if s.DeploymentLocation != nil {
		res.DeploymentLocation = &model.DeploymentLocation{
			Lat:   s.DeploymentLocation.Lat,
			Lng:   s.DeploymentLocation.Lng,
			Label: s.DeploymentLocation.Label,
		}
	}

	if s.PredecessorID != nil {
		str := s.PredecessorID.String()
		res.PredecessorID = &str
	}

	if s.SuccessorID != nil {
		str := s.SuccessorID.String()
		res.SuccessorID = &str
	}

	if s.SourceMessageID != nil {
		str := s.SourceMessageID.String()
		res.SourceMessageID = &str
	}

	res.DeploymentHistory = make([]*model.ResourceDeploymentPeriod, len(s.DeploymentHistory))
	for i, period := range s.DeploymentHistory {
		spID := period.SchadenplatzID.String()
		res.DeploymentHistory[i] = &model.ResourceDeploymentPeriod{
			StartedAt:        period.StartedAt,
			EndedAt:          period.EndedAt,
			SchadenplatzID:   spID,
			Formation:        mapResourceFormation(string(period.Formation)),
			Name:             period.Name,
			HomeLocationName: period.HomeLocationName,
			DeploymentLabel:  period.DeploymentLabel,
			Hauptaufgabe:     period.Hauptaufgabe,
			PersonnelCount:   period.PersonnelCount,
		}
	}

	return res
}

func mapResourceFormation(s string) model.ResourceFormation {
	switch resource.Formation(s) {
	case resource.FormationFW:
		return model.ResourceFormationFw
	case resource.FormationPOL:
		return model.ResourceFormationPol
	case resource.FormationARMEE:
		return model.ResourceFormationArmee
	case resource.FormationZS:
		return model.ResourceFormationZs
	case resource.FormationTECHNB:
		return model.ResourceFormationTechnb
	case resource.FormationSAN:
		return model.ResourceFormationSan
	case resource.FormationOTHER:
		return model.ResourceFormationOther
	default:
		return model.ResourceFormationOther
	}
}

func mapResourceUnitSize(s string) model.ResourceUnitSize {
	switch resource.UnitSize(s) {
	case resource.UnitSizeTrupp:
		return model.ResourceUnitSizeTrupp
	case resource.UnitSizeGruppe:
		return model.ResourceUnitSizeGruppe
	case resource.UnitSizeZug:
		return model.ResourceUnitSizeZug
	case resource.UnitSizeKompanie:
		return model.ResourceUnitSizeKompanie
	case resource.UnitSizeBataillon:
		return model.ResourceUnitSizeBataillon
	default:
		return model.ResourceUnitSizeTrupp
	}
}

func mapResourceStatus(s string) model.ResourceStatus {
	switch resource.ResourceStatus(s) {
	case resource.StatusAufgeboten:
		return model.ResourceStatusAufgeboten
	case resource.StatusEinsatzbereit:
		return model.ResourceStatusEinsatzbereit
	case resource.StatusEingesetzt:
		return model.ResourceStatusEingesetzt
	case resource.StatusAbgeloest:
		return model.ResourceStatusAbgeloest
	default:
		return model.ResourceStatusAufgeboten
	}
}

func mapContactMedium(s string) model.ContactMedium {
	switch resource.ContactMedium(s) {
	case resource.ContactMediumRadio:
		return model.ContactMediumRadio
	case resource.ContactMediumPhone:
		return model.ContactMediumPhone
	case resource.ContactMediumOther:
		return model.ContactMediumOther
	default:
		return model.ContactMediumOther
	}
}

func modelFormationToDomain(f model.ResourceFormation) resource.Formation {
	switch f {
	case model.ResourceFormationFw:
		return resource.FormationFW
	case model.ResourceFormationPol:
		return resource.FormationPOL
	case model.ResourceFormationArmee:
		return resource.FormationARMEE
	case model.ResourceFormationZs:
		return resource.FormationZS
	case model.ResourceFormationTechnb:
		return resource.FormationTECHNB
	case model.ResourceFormationSan:
		return resource.FormationSAN
	case model.ResourceFormationOther:
		return resource.FormationOTHER
	default:
		return resource.FormationOTHER
	}
}

func modelUnitSizeToDomain(s model.ResourceUnitSize) resource.UnitSize {
	switch s {
	case model.ResourceUnitSizeTrupp:
		return resource.UnitSizeTrupp
	case model.ResourceUnitSizeGruppe:
		return resource.UnitSizeGruppe
	case model.ResourceUnitSizeZug:
		return resource.UnitSizeZug
	case model.ResourceUnitSizeKompanie:
		return resource.UnitSizeKompanie
	case model.ResourceUnitSizeBataillon:
		return resource.UnitSizeBataillon
	default:
		return resource.UnitSizeTrupp
	}
}

func modelContactMediumToDomain(m model.ContactMedium) resource.ContactMedium {
	switch m {
	case model.ContactMediumRadio:
		return resource.ContactMediumRadio
	case model.ContactMediumPhone:
		return resource.ContactMediumPhone
	case model.ContactMediumOther:
		return resource.ContactMediumOther
	default:
		return resource.ContactMediumOther
	}
}

func parseUUID(id string) (uuid.UUID, error) {
	u, err := uuid.Parse(id)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%w: invalid id %q", shared.ErrInvalidInput, id)
	}

	return u, nil
}

// divisionsByID builds a lookup map for a division list.
func divisionsByID(divs []*outbound.DivisionRM) map[uuid.UUID]*outbound.DivisionRM {
	m := make(map[uuid.UUID]*outbound.DivisionRM, len(divs))
	for _, d := range divs {
		m[d.ID] = d
	}

	return m
}

// createIncidentPayloadFromResult builds a CreateIncidentPayload from the service result,
// building the access grants from aggregate state — no read-model read.
func createIncidentPayloadFromResult(r inbound.CreateIncidentResult) *model.CreateIncidentPayload {
	grants := make([]*model.IncidentAccessGrant, 0, len(r.AccessGrants))

	for _, g := range r.AccessGrants {
		grants = append(grants, &model.IncidentAccessGrant{
			IncidentID:    r.IncidentID.String(),
			PrincipalKind: principalKindFromDomain(g.Principal.Kind),
			PrincipalID:   g.Principal.ID,
			PrincipalName: g.Principal.ID,
			Role:          incidentRoleFromDomain(g.Role),
		})
	}

	return &model.CreateIncidentPayload{
		Incident:     incidentResultToModel(r),
		AccessMode:   incidentModeFromDomain(r.AccessMode),
		AccessGrants: grants,
	}
}

// defaultAccessResultToModel converts a DefaultAccessResult to the GraphQL DefaultAccess type.
func defaultAccessResultToModel(r inbound.DefaultAccessResult) *model.DefaultAccess {
	grants := make([]*model.DefaultAccessGrant, 0, len(r.Grants))

	for _, g := range r.Grants {
		grants = append(grants, &model.DefaultAccessGrant{
			PrincipalKind: principalKindFromDomain(g.Principal.Kind),
			PrincipalID:   g.Principal.ID,
			Role:          incidentRoleFromDomain(g.Role),
		})
	}

	return &model.DefaultAccess{
		Mode:   incidentModeFromDomain(r.Mode),
		Grants: grants,
	}
}

func featureChangeFromInput(in *model.FeatureChangeInput) (inbound.FeatureChange, error) {
	if in == nil {
		return inbound.FeatureChange{}, nil
	}

	change := inbound.FeatureChange{EffectiveAt: in.EffectiveAt}

	if in.MessageID != nil {
		id, err := parseUUID(*in.MessageID)
		if err != nil {
			return inbound.FeatureChange{}, err
		}

		msgID := shared.MessageID(id)
		change.MessageID = &msgID
	}

	return change, nil
}

func featureStateToModel(s inbound.FeatureState) *model.Feature {
	feature := &model.Feature{
		ID:         s.ID.String(),
		Geometry:   scalar.JSONMap(s.Geometry),
		Properties: scalar.JSONMap(s.Properties),
	}

	if !s.PlacedAt.IsZero() {
		placedAt := s.PlacedAt
		feature.PlacedAt = &placedAt
	}

	return feature
}

// withPlacements says on each feature when it first appeared on the timeline.
func withPlacements(layers []*model.Layer, placements map[uuid.UUID]time.Time) {
	for _, layer := range layers {
		for _, feature := range layer.Features {
			id, err := uuid.Parse(feature.ID)
			if err != nil {
				continue
			}

			if at, ok := placements[id]; ok {
				feature.PlacedAt = &at
			}
		}
	}
}

func featureChangeRMToModel(r *outbound.FeatureChangeRM) *model.FeatureChange {
	c := &model.FeatureChange{
		FeatureID:   r.FeatureID.String(),
		LayerID:     r.LayerID.String(),
		Change:      model.FeatureChangeKind(strings.ToUpper(r.Change)),
		EffectiveAt: r.EffectiveAt,
		RecordedAt:  r.RecordedAt,
		Actor:       r.Actor,
	}

	if r.MessageID != nil {
		id := r.MessageID.String()
		c.MessageID = &id
	}

	c.Geometry = jsonObject(r.Geometry)
	c.Properties = jsonObject(r.Properties)

	return c
}

// jsonObject decodes an opaque JSON object; an empty or non-object value yields nil.
func jsonObject(raw jsontext.Value) scalar.JSONMap {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}

	var m scalar.JSONMap
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil
	}

	return m
}

// layersAsOf rebuilds every layer's features as they were at asOf from the change history:
// all changes that take effect at or before asOf are folded in effective-time order (the
// order ListFeatureChanges returns). Features keep the z-order of their placement. The layer
// revision becomes the number of folded changes so clients still detect changes by revision.
func layersAsOf(layers []*model.Layer, changes []*outbound.FeatureChangeRM, asOf time.Time) []*model.Layer {
	type featureState struct {
		layerID    string
		geometry   scalar.JSONMap
		properties scalar.JSONMap
		removed    bool
	}

	states := make(map[string]*featureState)
	order := make([]string, 0)
	revisions := make(map[string]int)

	for _, c := range changes {
		if c.EffectiveAt.After(asOf) {
			continue
		}

		featureID := c.FeatureID.String()
		layerID := c.LayerID.String()

		switch c.Change {
		case "placed":
			if _, seen := states[featureID]; !seen {
				order = append(order, featureID)
			}

			states[featureID] = &featureState{
				layerID:    layerID,
				geometry:   jsonObject(c.Geometry),
				properties: jsonObject(c.Properties),
			}
		case "moved":
			if st := states[featureID]; st != nil {
				st.geometry = jsonObject(c.Geometry)
			}
		case "restyled":
			if st := states[featureID]; st != nil {
				st.properties = jsonObject(c.Properties)
			}
		case "removed":
			if st := states[featureID]; st != nil {
				st.removed = true
			}
		case "restored":
			if st := states[featureID]; st != nil {
				st.geometry = jsonObject(c.Geometry)
				st.properties = jsonObject(c.Properties)
				st.removed = false
			}
		}

		revisions[layerID]++
	}

	byLayer := make(map[string][]*model.Feature)

	for _, featureID := range order {
		st := states[featureID]
		if st.removed {
			continue
		}

		byLayer[st.layerID] = append(byLayer[st.layerID], &model.Feature{
			ID: featureID, Geometry: st.geometry, Properties: st.properties,
		})
	}

	out := make([]*model.Layer, len(layers))

	for i, l := range layers {
		cp := *l

		cp.Features = byLayer[l.ID]
		if cp.Features == nil {
			cp.Features = []*model.Feature{}
		}

		cp.Revision = revisions[l.ID]
		out[i] = &cp
	}

	return out
}

// reviewToModel maps the review of an incident's messages; nil when there is none (imported).
func reviewToModel(incidentID shared.IncidentID, r *kpi.Report) *model.IncidentReview {
	if r == nil {
		return nil
	}

	divisions := make([]*model.ReviewDivision, len(r.Divisions))
	for i, d := range r.Divisions {
		divisions[i] = &model.ReviewDivision{
			ID:           d.Division.ID.String(),
			Name:         d.Division.Name,
			Description:  d.Division.Description,
			Kind:         model.DivisionKind(d.Division.Kind),
			Assigned:     d.Assigned,
			Acknowledged: d.Acknowledged,
			Duration:     kpiDurationToModel(d.Duration),
		}
	}

	buckets := make([]*model.ReviewLoadBucket, len(r.Load.Buckets))
	for i, b := range r.Load.Buckets {
		buckets[i] = &model.ReviewLoadBucket{Start: b.Start, Entered: b.Entered, Backlog: b.Backlog}
	}

	load := &model.ReviewLoad{
		BucketSeconds: int(r.Load.BucketSize.Seconds()),
		Buckets:       buckets,
		PeakEntered:   r.Load.PeakEntered,
		PeakBacklog:   r.Load.PeakBacklog,
	}
	if r.Load.PeakEntered > 0 {
		load.PeakEnteredAt = &r.Load.PeakEnteredAt
	}

	if r.Load.PeakBacklog > 0 {
		load.PeakBacklogAt = &r.Load.PeakBacklogAt
	}

	return &model.IncidentReview{
		IncidentID:   incidentID.String(),
		OpenedAt:     r.OpenedAt,
		ClosedAt:     r.ClosedAt,
		MessageCount: r.Messages,
		Triage:       kpiMetricToModel(r.Triage),
		Draw:         kpiMetricToModel(r.Draw),
		TriageHigh: &model.ReviewPriorityGroup{
			Count:    r.TriageHigh.Count,
			Duration: kpiDurationToModel(r.TriageHigh.Duration),
		},
		TriageNormal: &model.ReviewPriorityGroup{
			Count:    r.TriageNormal.Count,
			Duration: kpiDurationToModel(r.TriageNormal.Duration),
		},
		Divisions:  divisions,
		Unassigned: r.Unassigned,
		Rework: &model.ReviewRework{
			Total:                r.Rework.Total,
			MoreInfo:             r.Rework.MoreInfo,
			Reset:                r.Rework.Reset,
			CorrectedAfterTriage: r.Rework.CorrectedAfterTriage,
			Reworked:             r.Rework.Reworked,
		},
		ReportingLag: kpiDurationToModel(r.ReportingLag),
		Load:         load,
	}
}

func benchmarkToModel(b kpi.Benchmark) *model.ReviewBenchmark {
	return &model.ReviewBenchmark{
		Value:      b.Value,
		Peers:      b.Peers,
		Sufficient: b.Sufficient,
		Lowest:     b.Lowest,
		Q1:         b.Q1,
		Median:     b.Median,
		Q3:         b.Q3,
		Highest:    b.Highest,
		BetterThan: b.BetterThan,
	}
}

func comparisonToModel(c kpi.Comparison) *model.ReviewComparison {
	return &model.ReviewComparison{
		TriageMedian: benchmarkToModel(c.TriageMedian),
		TriageRatio:  benchmarkToModel(c.TriageRatio),
		DrawMedian:   benchmarkToModel(c.DrawMedian),
		DrawRatio:    benchmarkToModel(c.DrawRatio),
	}
}

// summaryFromReviewModel is the headline of a review that was already worked out and mapped, so
// comparing it needs no second pass over the messages. It is the inverse of what reviewToModel
// keeps of kpi.Summarize; a test holds the two together.
func summaryFromReviewModel(r *model.IncidentReview) kpi.Summary {
	ms := func(d *model.KpiDuration, seconds func(*model.KpiDuration) float64) int64 {
		if d == nil {
			return 0
		}

		return int64(math.Round(seconds(d) * 1000))
	}
	median := func(d *model.KpiDuration) float64 { return d.MedianSeconds }
	p90 := func(d *model.KpiDuration) float64 { return d.P90Seconds }
	samples := func(d *model.KpiDuration) int {
		if d == nil {
			return 0
		}

		return d.Count
	}

	return kpi.Summary{
		Version:  kpi.SummaryVersion,
		Messages: r.MessageCount,

		TriageTotal:     r.Triage.Total,
		TriageCompleted: r.Triage.Completed,
		TriageSamples:   samples(r.Triage.Duration),
		TriageMedianMs:  ms(r.Triage.Duration, median),
		TriageP90Ms:     ms(r.Triage.Duration, p90),

		DrawTotal:     r.Draw.Total,
		DrawCompleted: r.Draw.Completed,
		DrawSamples:   samples(r.Draw.Duration),
		DrawMedianMs:  ms(r.Draw.Duration, median),
		DrawP90Ms:     ms(r.Draw.Duration, p90),
	}
}

func kpiMetricToModel(m kpi.Metric) *model.KpiMetric {
	return &model.KpiMetric{
		Total:     m.Total,
		Completed: m.Completed,
		Ratio:     m.Ratio(),
		Duration:  kpiDurationToModel(m.Duration),

		Distribution: kpiDistributionToModel(m.Distribution),
	}
}

func kpiDistributionToModel(buckets []kpi.DurationBucket) []*model.KpiBucket {
	out := make([]*model.KpiBucket, len(buckets))

	for i, b := range buckets {
		out[i] = &model.KpiBucket{FromSeconds: b.From.Seconds(), Count: b.Count}

		if b.To > 0 {
			to := b.To.Seconds()
			out[i].ToSeconds = &to
		}
	}

	return out
}

// kpiDurationToModel is nil when no message had a duration.
func kpiDurationToModel(s kpi.Stats) *model.KpiDuration {
	if s.Count == 0 {
		return nil
	}

	return &model.KpiDuration{
		Count:         s.Count,
		MedianSeconds: s.Median.Seconds(),
		P90Seconds:    s.P90.Seconds(),
		MaxSeconds:    s.Max.Seconds(),
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Tour mapping
// ──────────────────────────────────────────────────────────────────────────────

func tourCompletionToModel(c inbound.TourCompletion) *model.TourCompletion {
	return &model.TourCompletion{
		TourID:      c.TourID,
		Version:     c.Version,
		CompletedAt: c.CompletedAt,
	}
}
