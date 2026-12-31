// Public surface of the anti-corruption layer.
// Components and views import ONLY from this module (via the "api" path alias).
// @apollo/client must never be imported outside src/api/.

export type { ApiErrorCode } from "./errors";
export { ApiError, isApiError } from "./errors";
export type { CommandHook, CommandState, QueryResult } from "./result";

// Access control
export type {
  AccessGroupsData,
  DefaultAccessData,
  GroupMembersData,
  IncidentAccessData,
  IncidentAccessModeData,
  GlobalRolesData,
  UsersData,
} from "./access";
export type {
  ChangeIncidentAccessModeArgs,
  CreateAccessGroupArgs,
  DefaultRoleArgs,
  GlobalRoleArgs,
  GroupMemberArgs,
  IncidentRoleArgs,
  RenameAccessGroupArgs,
  UpdateAccessGroupDescriptionArgs,
} from "./access";
export {
  useAccessGroups,
  useAccessUsers,
  useAddGroupMember,
  useArchiveAccessGroup,
  useChangeIncidentAccessMode,
  useCreateAccessGroup,
  useDefaultAccess,
  useGlobalRoles,
  useMyGlobalRoles,
  useGrantDefaultRole,
  useGrantGlobalRole,
  useGrantIncidentRole,
  useGroupMembers,
  useIncidentAccess,
  useIncidentAccessMode,
  useRemoveGroupMember,
  useRenameAccessGroup,
  useUpdateAccessGroupDescription,
  useRevokeDefaultRole,
  useRevokeGlobalRole,
  useRevokeIncidentRole,
  useSetDefaultAccessMode,
} from "./access";

// Incident aggregate
export type {
  CreateIncidentArgs,
  IncidentDetailsData,
  IncidentReviewData,
  IncidentsData,
  LinkIncidentParentArgs,
  UnlinkIncidentParentArgs,
  UpdateIncidentArgs,
} from "./incident";
export {
  afterIncidentWrite,
  useCloseIncident,
  useCreateIncident,
  useDeleteIncident,
  useIncidentDetails,
  useIncidentReview,
  useIncidents,
  useLinkIncidentParent,
  useReopenIncident,
  useUnlinkIncidentParent,
  useUpdateIncident,
} from "./incident";

// Incident export and import
export type { ConfirmImportArgs, UploadImportArgs, UploadState } from "./transfer";
export {
  downloadIncidentExport,
  incidentExportUrl,
  useBeginImport,
  useConfirmImport,
  useDiscardImport,
  useImportStatus,
  usePreviewImport,
  useUploadImport,
} from "./transfer";

// Message aggregate
export type {
  CreateMessageArgs,
  IncidentMessagesData,
  JournalMessagesData,
  MessageForTriageData,
  SchadenplatzCasualtyInput,
  TriageMessageArgs,
  UpdateMessageArgs,
} from "./message";
export {
  useCreateMessage,
  useHasIncidentMessages,
  useIncidentMessages,
  useJournalMessages,
  useMessageForTriage,
  useRemoveAttachment,
  useTriageMessage,
  useUpdateMessage,
  useUploadAttachment,
} from "./message";

// Resource aggregate
export type {
  AlertResourceArgs,
  ChildIncidentCasualties,
  ContactMedium,
  IncidentResourcesData,
  Resource,
  ResourceContact,
  ResourceDeploymentLocation,
  ResourceDeploymentPeriod,
  ResourceFormation,
  ResourceHomeLocation,
  ResourceStatus,
  ResourceUnitSize,
  SchadenplatzWithResources,
} from "./resource";
export {
  useAlertResource,
  useChangeHauptaufgabe,
  useDeployResource,
  useHandOver,
  useIncidentResources,
  useMarkResourceReady,
  useReactivateResource,
  useReassignResource,
  useRelieveResource,
  useStandDownResource,
  useUpdateContact,
  useUpdateDeploymentLocation,
  useUpdatePersonnelCount,
  useRenameResource,
} from "./resource";

// Schadenplatz aggregate
export type { CasualtyDeltas as SchadenplatzCasualtyDeltas } from "./schadenplatz";
export { useCreateSchadenplatz, useRecordCasualties } from "./schadenplatz";

// Completed tours of the UI
export type { RecordTourCompletionArgs, TourCompletionsData } from "./tour";
export { useRecordTourCompletion, useTourCompletions } from "./tour";

// Layer aggregate
export type {
  AddFeatureArgs,
  AddLayerArgs,
  DeleteFeatureArgs,
  FeatureHalo,
  HaloKind,
  LayersData,
  LocalRemoval,
  ModifyFeatureArgs,
} from "./layer";
export {
  afterLayerWrite,
  cleanFeature,
  convertFeatureToGeoJsonFeature,
  layerToFeatureCollection,
  useAddFeature,
  useAddLayer,
  useDeleteFeature,
  LIVE_POLL_INTERVAL_MS,
  useFeatureMessages,
  useLayersForIncident,
  useFeatureChangeTimes,
  useMessageFeatureHalos,
  withLocalRemovals,
  useModifyFeature,
  useRestoreFeature,
} from "./layer";
