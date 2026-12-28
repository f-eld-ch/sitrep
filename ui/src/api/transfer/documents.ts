import { gql, type TypedDocumentNode } from "@apollo/client";
import type {
  BeginIncidentImportMutation,
  BeginIncidentImportMutationVariables,
  ConfirmIncidentImportMutation,
  ConfirmIncidentImportMutationVariables,
  DiscardIncidentImportMutation,
  DiscardIncidentImportMutationVariables,
  IncidentImportStatusQuery,
  IncidentImportStatusQueryVariables,
  PreviewIncidentImportMutation,
  PreviewIncidentImportMutationVariables,
} from "gql/next";

const IMPORT_FIELDS = gql`
  fragment IncidentImportFields on IncidentImport {
    id
    state
    uploadedBytes
    processedEvents
    totalEvents
    incidentId
    finalized
    warnings
    errorCode
    errorMessage
    preview {
      sourceInstance
      sitrepVersion
      sourceIncidentId
      incidentName
      exportedAt
      firstEventAt
      lastEventAt
      events
      messages
      layers
      features
      resources
      schadenplaetze
      attachments
      attachmentBytes
      includesAttachments
      unsupported
      exists
      signed
      signature
      signer
      signerKeyId
      signatureReason
    }
  }
`;

export const INCIDENT_IMPORT_STATUS: TypedDocumentNode<
  IncidentImportStatusQuery,
  IncidentImportStatusQueryVariables
> = gql`
  query IncidentImportStatus($id: ID!) {
    incidentImportStatus(id: $id) {
      ...IncidentImportFields
    }
  }
  ${IMPORT_FIELDS}
`;

export const BEGIN_INCIDENT_IMPORT: TypedDocumentNode<
  BeginIncidentImportMutation,
  BeginIncidentImportMutationVariables
> = gql`
  mutation BeginIncidentImport {
    beginIncidentImport {
      ...IncidentImportFields
    }
  }
  ${IMPORT_FIELDS}
`;

export const PREVIEW_INCIDENT_IMPORT: TypedDocumentNode<
  PreviewIncidentImportMutation,
  PreviewIncidentImportMutationVariables
> = gql`
  mutation PreviewIncidentImport($id: ID!) {
    previewIncidentImport(id: $id) {
      ...IncidentImportFields
    }
  }
  ${IMPORT_FIELDS}
`;

export const CONFIRM_INCIDENT_IMPORT: TypedDocumentNode<
  ConfirmIncidentImportMutation,
  ConfirmIncidentImportMutationVariables
> = gql`
  mutation ConfirmIncidentImport($id: ID!, $input: ConfirmIncidentImportInput!) {
    confirmIncidentImport(id: $id, input: $input) {
      ...IncidentImportFields
    }
  }
  ${IMPORT_FIELDS}
`;

export const DISCARD_INCIDENT_IMPORT: TypedDocumentNode<
  DiscardIncidentImportMutation,
  DiscardIncidentImportMutationVariables
> = gql`
  mutation DiscardIncidentImport($id: ID!) {
    discardIncidentImport(id: $id)
  }
`;
