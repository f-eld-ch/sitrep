import { useMutation } from "@apollo/client/react";
import { GET_INCIDENT_MESSAGES } from "../message/documents";
import { apiErrorFromApolloError, rethrowAsApiError } from "../errors";
import type { CommandHook, CommandState } from "../result";
import {
  CLOSE_INCIDENT,
  CREATE_INCIDENT,
  CREATE_INCIDENT_WITH_PARENT,
  DELETE_INCIDENT,
  GET_INCIDENT_DETAILS,
  GET_INCIDENTS,
  LINK_INCIDENT_PARENT,
  REOPEN_INCIDENT,
  UNLINK_INCIDENT_PARENT,
  UPDATE_INCIDENT,
} from "./documents";

export interface CreateIncidentArgs {
  name: string;
  parentId?: string;
  location: string;
  divisions: { name: string; description: string }[];
  /** Optional extra layer; the backend always creates the Nachrichtenkarte layer itself. */
  layerName?: string;
}

export interface UpdateIncidentArgs {
  incidentId: string;
  name: string;
  location: string;
  divisions: { id?: string; name: string; description: string }[];
}

export interface LinkIncidentParentArgs {
  childId: string;
  parentId: string;
}

export interface UnlinkIncidentParentArgs {
  childId: string;
  parentId?: string | null;
}

export function useCreateIncident(): CommandHook<CreateIncidentArgs, { incidentId: string }> {
  const [mutate, { loading, error }] = useMutation(CREATE_INCIDENT);
  const [mutateWithParent, { loading: loadingWithParent, error: errorWithParent }] = useMutation(
    CREATE_INCIDENT_WITH_PARENT,
  );
  const mutationError = error ?? errorWithParent;

  const state: CommandState = {
    loading: loading || loadingWithParent,
    error: mutationError ? apiErrorFromApolloError(mutationError) : undefined,
  };

  const createIncident = async (args: CreateIncidentArgs): Promise<{ incidentId: string }> => {
    const variables = {
      name: args.name,
      location: args.location || undefined,
      divisions: args.divisions,
      layers: args.layerName ? [{ name: args.layerName }] : [],
    };
    // The list entry of a just-created incident, with every field GET_INCIDENTS selects: a missing
    // one makes Apollo log "Missing field" and leaves the entry incomplete until the next poll.
    // The creator owns the incident, so the permission flags are not taken from the response, which
    // can still lag behind the access projection.
    const updateIncidentCache = (
      newIncident: NonNullable<
        NonNullable<Awaited<ReturnType<typeof mutate>>["data"]>["createIncident"]
      >["incident"],
      accessMode: NonNullable<
        NonNullable<Awaited<ReturnType<typeof mutate>>["data"]>["createIncident"]
      >["accessMode"],
    ) => {
      const now = new Date().toISOString();

      return {
        id: newIncident.id,
        name: newIncident.name,
        parentId: args.parentId ?? null,
        createdAt: now,
        updatedAt: now,
        closedAt: null,
        isClosed: false,
        hasReview: false,
        canWrite: true,
        canManage: true,
        canDelete: true,
        accessMode,
        location: newIncident.location ?? null,
      };
    };

    // Seed the detail and messages caches so the editor and journal pages render
    // immediately without a network round-trip that would race the projector.
    const seedEditorCaches = (
      cache: Parameters<NonNullable<Parameters<typeof mutate>[0]["update"]>>[0],
      incident: NonNullable<
        NonNullable<Awaited<ReturnType<typeof mutate>>["data"]>["createIncident"]
      >["incident"],
    ) => {
      cache.writeQuery({
        query: GET_INCIDENT_DETAILS,
        variables: { incidentId: incident.id },
        // The creator owns the incident, so may export it.
        data: { incident: { ...incident, canExport: true } },
      });
      // A brand-new incident has no messages — seed with an empty list so the
      // journal page renders without waiting for the projector to index the incident.
      cache.writeQuery({
        query: GET_INCIDENT_MESSAGES,
        variables: { incidentId: incident.id },
        data: {
          // Spread the response incident so its __typename comes along: without it the entry is
          // not normalized and replaces the Incident reference written above, discarding the
          // seeded details.
          incident: { ...incident, messages: [] },
        },
      });
    };

    const result = args.parentId
      ? await mutateWithParent({
          variables: { ...variables, parentId: args.parentId },
          update(cache, { data }) {
            if (!data?.createIncident?.incident) return;
            const cached = cache.readQuery({ query: GET_INCIDENTS });
            if (cached) {
              cache.writeQuery({
                query: GET_INCIDENTS,
                data: {
                  incidents: [
                    ...cached.incidents,
                    updateIncidentCache(
                      data.createIncident.incident,
                      data.createIncident.accessMode,
                    ),
                  ],
                },
              });
            }
            seedEditorCaches(cache, data.createIncident.incident);
          },
        }).catch(rethrowAsApiError)
      : await mutate({
          variables,
          update(cache, { data }) {
            if (!data?.createIncident?.incident) return;
            const cached = cache.readQuery({ query: GET_INCIDENTS });
            if (cached) {
              cache.writeQuery({
                query: GET_INCIDENTS,
                data: {
                  incidents: [
                    ...cached.incidents,
                    updateIncidentCache(
                      data.createIncident.incident,
                      data.createIncident.accessMode,
                    ),
                  ],
                },
              });
            }
            seedEditorCaches(cache, data.createIncident.incident);
          },
        }).catch(rethrowAsApiError);

    const incidentId = result.data?.createIncident?.incident?.id;
    if (!incidentId)
      throw Object.assign(new Error("Create incident failed"), { code: "UNKNOWN" as const });
    return { incidentId };
  };

  return [createIncident, state];
}

export function useUpdateIncident(): CommandHook<UpdateIncidentArgs> {
  const [mutate, { loading, error }] = useMutation(UPDATE_INCIDENT);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const updateIncident = async (args: UpdateIncidentArgs): Promise<void> => {
    await mutate({
      variables: {
        id: args.incidentId,
        name: args.name,
        location: args.location ?? undefined,
        divisions: args.divisions,
      },
      // Apollo normalizes Incident:${id} — list and detail queries update automatically.
    }).catch(rethrowAsApiError);
  };

  return [updateIncident, state];
}

export function useCloseIncident(): CommandHook<{ incidentId: string }> {
  const [mutate, { loading, error }] = useMutation(CLOSE_INCIDENT);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const closeIncident = async ({ incidentId }: { incidentId: string }): Promise<void> => {
    await mutate({
      variables: { id: incidentId },
      // Apollo normalizes Incident:${id} — isClosed/closedAt update automatically.
    }).catch(rethrowAsApiError);
  };

  return [closeIncident, state];
}

export function useReopenIncident(): CommandHook<{ incidentId: string }> {
  const [mutate, { loading, error }] = useMutation(REOPEN_INCIDENT);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const reopenIncident = async ({ incidentId }: { incidentId: string }): Promise<void> => {
    await mutate({
      variables: { id: incidentId },
      // Apollo normalizes Incident:${id} — isClosed/closedAt update automatically.
    }).catch(rethrowAsApiError);
  };

  return [reopenIncident, state];
}

export function useDeleteIncident(): CommandHook<{ incidentId: string }> {
  const [mutate, { loading, error }] = useMutation(DELETE_INCIDENT);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const deleteIncident = async ({ incidentId }: { incidentId: string }): Promise<void> => {
    await mutate({
      variables: { id: incidentId },
      update(cache) {
        cache.evict({ id: cache.identify({ __typename: "Incident", id: incidentId }) });
        cache.gc();
      },
    }).catch(rethrowAsApiError);
  };

  return [deleteIncident, state];
}

export function useLinkIncidentParent(): CommandHook<LinkIncidentParentArgs> {
  const [mutate, { loading, error }] = useMutation(LINK_INCIDENT_PARENT);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const linkIncidentParent = async (args: LinkIncidentParentArgs): Promise<void> => {
    await mutate({
      variables: { childId: args.childId, parentId: args.parentId },
    }).catch(rethrowAsApiError);
  };

  return [linkIncidentParent, state];
}

export function useUnlinkIncidentParent(): CommandHook<UnlinkIncidentParentArgs> {
  const [mutate, { loading, error }] = useMutation(UNLINK_INCIDENT_PARENT);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const unlinkIncidentParent = async (args: UnlinkIncidentParentArgs): Promise<void> => {
    await mutate({
      variables: { childId: args.childId },
    }).catch(rethrowAsApiError);
  };

  return [unlinkIncidentParent, state];
}
