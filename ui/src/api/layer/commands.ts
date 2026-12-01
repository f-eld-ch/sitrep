import { useApolloClient, useMutation } from "@apollo/client/react";
import type { Feature, GeoJsonProperties, Geometry } from "geojson";
import { apiErrorFromApolloError, rethrowAsApiError } from "../errors";
import { omitBy } from "utils/omitBy";
import type { CommandHook, CommandState } from "../result";
import { featureChangeVariable, layersVariables, type FeatureChangeArgs } from "./variables";
import {
  ADD_FEATURE,
  CREATE_LAYER,
  DELETE_FEATURE,
  GET_LAYERS,
  MODIFY_FEATURE,
  RESTORE_FEATURE,
} from "./documents";

/** Set by the server; they come back on a feature but are not part of what is saved. */
const SERVER_SET_PROPERTIES = new Set([
  "createdAt",
  "updatedAt",
  "deletedAt",
  "layerId",
  "featureId",
]);

export function cleanFeature(f: Feature): Feature<Geometry, GeoJsonProperties> {
  return {
    type: "Feature",
    id: f.id,
    geometry: f.geometry,
    properties: omitBy(f.properties, (_value, key) =>
      SERVER_SET_PROPERTIES.has(key),
    ) as GeoJsonProperties,
  };
}

export interface AddFeatureArgs {
  layerId: string;
  /** Client-side identifier (the draw id). The server derives and returns the feature id. */
  clientKey: string;
  geometry: unknown;
  properties: unknown;
  incidentId: string;
  /** When the change takes effect; required on the message map layer. */
  change?: FeatureChangeArgs;
  /** The point on the timeline the map currently shows; selects the layers result to update. */
  asOf?: Date;
}

export interface ModifyFeatureArgs {
  id: string;
  /** Sparse: omit to leave unchanged server-side. */
  geometry?: unknown;
  /** Sparse: omit to leave unchanged server-side. */
  properties?: unknown;
  /** Full current geometry — used for the optimistic cache write. */
  currentGeometry: unknown;
  /** Full current properties — used for the optimistic cache write. */
  currentProperties: unknown;
  incidentId: string;
  change?: FeatureChangeArgs;
  asOf?: Date;
}

export interface DeleteFeatureArgs {
  id: string;
  incidentId: string;
  change?: FeatureChangeArgs;
  asOf?: Date;
}

export interface RestoreFeatureArgs {
  id: string;
  /** The layer the feature is on, to put it back into the cached map. */
  layerId: string;
  incidentId: string;
  /** How the feature last looked; shown at once, before the server has answered. */
  current: { geometry: unknown; properties: unknown };
  change?: FeatureChangeArgs;
  asOf?: Date;
}

export interface AddLayerArgs {
  incidentId: string;
  name: string;
}

export function useAddFeature(): CommandHook<AddFeatureArgs, { featureId: string }> {
  const [mutate, { loading, error }] = useMutation(ADD_FEATURE);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const addFeature = async (args: AddFeatureArgs): Promise<{ featureId: string }> => {
    const result = await mutate({
      variables: {
        incidentId: args.incidentId,
        layerId: args.layerId,
        clientKey: args.clientKey,
        geometry: args.geometry as unknown as import("geojson").Geometry,
        properties: args.properties as Record<string, unknown>,
        change: featureChangeVariable(args.change),
      },
      update(cache, { data }) {
        if (!data?.addFeature) return;
        const newFeature = data.addFeature;
        const variables = layersVariables(args.incidentId, args.asOf);
        const cached = cache.readQuery({ query: GET_LAYERS, variables });
        if (!cached?.layersForIncident) return;
        cache.writeQuery({
          query: GET_LAYERS,
          variables,
          data: {
            layersForIncident: cached.layersForIncident.map((layer) =>
              layer.id === args.layerId
                ? { ...layer, features: [...layer.features, newFeature] }
                : layer,
            ),
          },
        });
      },
    }).catch(rethrowAsApiError);
    const featureId = result.data?.addFeature?.id;
    if (!featureId) throw new Error("Failed to add feature");
    return { featureId };
  };

  return [addFeature, state];
}

export function useModifyFeature(): CommandHook<ModifyFeatureArgs> {
  const [mutate, { loading, error }] = useMutation(MODIFY_FEATURE);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const modifyFeature = async (args: ModifyFeatureArgs): Promise<void> => {
    await mutate({
      variables: {
        id: args.id,
        geometry: args.geometry as unknown as import("geojson").Geometry,
        properties: args.properties as Record<string, unknown>,
        change: featureChangeVariable(args.change),
      },
      optimisticResponse: {
        modifyFeature: {
          id: args.id,
          geometry: args.currentGeometry,
          properties: args.currentProperties,
          // A time the user gives is the feature's time: the label follows it at once.
          ...(args.change?.effectiveAt && !args.change.messageId
            ? { placedAt: args.change.effectiveAt.toISOString() }
            : {}),
        },
      } as never,
      update(cache) {
        // The server answers with the feature's latest state, which can be newer than the
        // point on the timeline the map shows (an edit for an older message). Restore the
        // state as of that point until the next poll delivers it.
        if (!args.asOf) return;
        cache.modify({
          id: cache.identify({ __typename: "Feature", id: args.id }),
          fields: {
            geometry: () => args.currentGeometry as never,
            properties: () => args.currentProperties as never,
          },
        });
      },
    }).catch(rethrowAsApiError);
  };

  return [modifyFeature, state];
}

export function useDeleteFeature(): CommandHook<DeleteFeatureArgs> {
  const [mutate, { loading, error }] = useMutation(DELETE_FEATURE);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const deleteFeature = async (args: DeleteFeatureArgs): Promise<void> => {
    await mutate({
      variables: { id: args.id, change: featureChangeVariable(args.change) },
      update(cache) {
        const variables = layersVariables(args.incidentId, args.asOf);
        const cached = cache.readQuery({ query: GET_LAYERS, variables });
        if (!cached?.layersForIncident) return;
        cache.writeQuery({
          query: GET_LAYERS,
          variables,
          data: {
            layersForIncident: cached.layersForIncident.map((layer) => ({
              ...layer,
              features: layer.features.filter((f) => f.id !== args.id),
            })),
          },
        });
        cache.evict({ id: cache.identify({ __typename: "Feature", id: args.id }) });
        cache.gc();
      },
    }).catch(rethrowAsApiError);
  };

  return [deleteFeature, state];
}

export function useRestoreFeature(): CommandHook<RestoreFeatureArgs> {
  const [mutate, { loading, error }] = useMutation(RESTORE_FEATURE);

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const restoreFeature = async (args: RestoreFeatureArgs): Promise<void> => {
    await mutate({
      variables: { id: args.id, change: featureChangeVariable(args.change) },
      optimisticResponse: {
        restoreFeature: {
          __typename: "Feature",
          id: args.id,
          geometry: args.current.geometry,
          properties: args.current.properties,
        },
      } as never,
      update(cache, { data }) {
        if (!data?.restoreFeature) return;
        const restored = data.restoreFeature;
        const variables = layersVariables(args.incidentId, args.asOf);
        const cached = cache.readQuery({ query: GET_LAYERS, variables });
        if (!cached?.layersForIncident) return;
        cache.writeQuery({
          query: GET_LAYERS,
          variables,
          data: {
            layersForIncident: cached.layersForIncident.map((layer) =>
              layer.id === args.layerId
                ? {
                    ...layer,
                    features: [...layer.features.filter((f) => f.id !== args.id), restored],
                  }
                : layer,
            ),
          },
        });
      },
    }).catch(rethrowAsApiError);
  };

  return [restoreFeature, state];
}

export function useAddLayer(): CommandHook<AddLayerArgs, { layerId: string }> {
  const [mutate, { loading, error }] = useMutation(CREATE_LAYER);
  const { cache } = useApolloClient();

  const state: CommandState = {
    loading,
    error: error ? apiErrorFromApolloError(error) : undefined,
  };

  const addLayer = async (args: AddLayerArgs): Promise<{ layerId: string }> => {
    // The layer shows up at once, as the server will answer: the incident's own layers carry its name.
    const own = cache
      .readQuery({ query: GET_LAYERS, variables: { incidentId: args.incidentId } })
      ?.layersForIncident.find((layer) => layer.sourceIncidentId === args.incidentId);
    const result = await mutate({
      variables: { incidentId: args.incidentId, name: args.name },
      optimisticResponse: {
        createLayer: {
          __typename: "Layer",
          id: `pending-layer-${crypto.randomUUID()}`,
          sourceIncidentId: args.incidentId,
          sourceIncidentName: own?.sourceIncidentName ?? "",
          name: args.name,
          kind: "STANDARD",
        },
      } as never,
      update(cache, { data }) {
        if (!data?.createLayer) return;
        const newLayer = data.createLayer;
        const cached = cache.readQuery({
          query: GET_LAYERS,
          variables: { incidentId: args.incidentId },
        });
        if (!cached) return;
        cache.writeQuery({
          query: GET_LAYERS,
          variables: { incidentId: args.incidentId },
          data: {
            layersForIncident: [
              ...(cached.layersForIncident ?? []),
              { ...newLayer, revision: 0, features: [] },
            ],
          },
        });
      },
    }).catch(rethrowAsApiError);
    const layerId = result.data?.createLayer?.id;
    if (!layerId) throw new Error("Failed to add layer");
    return { layerId };
  };

  return [addLayer, state];
}
