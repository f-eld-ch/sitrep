package graphql

import (
	"context"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/adapter/inbound/graphql/model"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

// importCall resolves the actor and the import ID that every import operation needs.
func importCall(ctx context.Context, id string) (identity.Actor, uuid.UUID, error) {
	actor, err := identity.ActorFrom(ctx)
	if err != nil {
		return identity.Actor{}, uuid.UUID{}, err
	}

	importID, err := parseUUID(id)

	return actor, importID, err
}

func importOptionsFromInput(in model.ConfirmIncidentImportInput) (inbound.ImportOptions, error) {
	opts := inbound.ImportOptions{
		Mode:    inbound.ImportMode(in.Mode),
		Shift:   inbound.ShiftNone,
		ShiftTo: in.ShiftTo,
	}

	if in.ShiftKind != nil {
		opts.Shift = inbound.ImportShiftKind(*in.ShiftKind)
	}

	if in.WholeDays != nil {
		opts.WholeDays = *in.WholeDays
	}

	if in.ParentID != nil {
		parent, err := parseUUID(*in.ParentID)
		if err != nil {
			return opts, err
		}

		p := shared.IncidentID(parent)
		opts.ParentID = &p
	}

	return opts, nil
}

func importStatusToModel(st inbound.ImportStatus) *model.IncidentImport {
	out := &model.IncidentImport{
		ID:              st.ID.String(),
		State:           model.ImportState(st.State),
		UploadedBytes:   int(st.UploadedBytes),
		ProcessedEvents: int(st.ProcessedEvents),
		TotalEvents:     int(st.TotalEvents),
		Finalized:       st.Finalized,
		Warnings:        st.Warnings,
	}

	if out.Warnings == nil {
		out.Warnings = []string{}
	}

	if st.IncidentID != nil {
		id := st.IncidentID.String()
		out.IncidentID = &id
	}

	if st.ErrorCode != "" {
		out.ErrorCode = &st.ErrorCode
	}

	if st.ErrorMessage != "" {
		out.ErrorMessage = &st.ErrorMessage
	}

	if p := st.Preview; p != nil {
		unsupported := p.Unsupported
		if unsupported == nil {
			unsupported = []string{}
		}

		out.Preview = &model.IncidentImportPreview{
			SourceInstance: p.SourceInstance, SitrepVersion: p.SitrepVersion,
			SourceIncidentID: p.SourceIncidentID.String(), IncidentName: p.IncidentName,
			ExportedAt: p.ExportedAt, FirstEventAt: p.FirstEventAt, LastEventAt: p.LastEventAt,
			Events: int(p.Events), Messages: p.Messages, Layers: p.Layers, Features: p.Features,
			Resources: p.Resources, Schadenplaetze: p.Schadenplaetze, Attachments: p.Attachments,
			AttachmentBytes: int(p.AttachmentBytes), IncludesAttachments: p.IncludesAttachments,
			Unsupported: unsupported, Exists: p.Exists, Signed: p.Signed,
			Signature: signatureOf(p.Signature), Signer: p.Signer, SignerKeyID: p.SignerKeyID,
			SignatureReason: p.SignatureReason,
		}
	}

	return out
}

// signatureOf maps the stored outcome; a preview kept from before signatures existed has none.
func signatureOf(s string) model.ImportSignature {
	if s == "" {
		return model.ImportSignatureNone
	}

	return model.ImportSignature(s)
}
