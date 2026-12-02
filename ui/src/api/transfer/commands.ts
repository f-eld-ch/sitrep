import { useMutation } from "@apollo/client/react";
import { useState } from "react";
import type { ImportMode, ImportShiftKind, IncidentImport } from "types";
import { ApiError, apiErrorFromApolloError, rethrowAsApiError } from "../errors";
import { afterIncidentWrite } from "../incident/invalidate";
import type { CommandHook, CommandState } from "../result";
import {
  BEGIN_INCIDENT_IMPORT,
  CONFIRM_INCIDENT_IMPORT,
  DISCARD_INCIDENT_IMPORT,
  PREVIEW_INCIDENT_IMPORT,
} from "./documents";
import { toIncidentImport } from "./mapper";
import { uploadBundle } from "./upload";

export interface ConfirmImportArgs {
  id: string;
  mode: ImportMode;
  /** Only for a copy. */
  shiftKind?: ImportShiftKind;
  shiftTo?: Date;
  /** Keep clock times across daylight saving: the shift is a whole number of days. */
  wholeDays?: boolean;
  parentId?: string;
}

function stateOf(loading: boolean, error: { message: string } | undefined): CommandState {
  return { loading, error: error ? apiErrorFromApolloError(error) : undefined };
}

export function useBeginImport(): CommandHook<void, IncidentImport> {
  const [mutate, { loading, error }] = useMutation(BEGIN_INCIDENT_IMPORT);

  const begin = async (): Promise<IncidentImport> => {
    const result = await mutate().catch(rethrowAsApiError);
    if (!result.data) throw new ApiError("UNKNOWN");

    return toIncidentImport(result.data.beginIncidentImport);
  };

  return [begin, stateOf(loading, error)];
}

export function usePreviewImport(): CommandHook<{ id: string }, IncidentImport> {
  const [mutate, { loading, error }] = useMutation(PREVIEW_INCIDENT_IMPORT);

  const preview = async ({ id }: { id: string }): Promise<IncidentImport> => {
    const result = await mutate({ variables: { id } }).catch(rethrowAsApiError);
    if (!result.data) throw new ApiError("UNKNOWN");

    return toIncidentImport(result.data.previewIncidentImport);
  };

  return [preview, stateOf(loading, error)];
}

export function useConfirmImport(): CommandHook<ConfirmImportArgs, IncidentImport> {
  const [mutate, { loading, error }] = useMutation(CONFIRM_INCIDENT_IMPORT, {
    // The imported incident shows up in the list once the job is done; refreshing the list now
    // only makes the next poll find it sooner.
    refetchQueries: afterIncidentWrite(),
  });

  const confirm = async (args: ConfirmImportArgs): Promise<IncidentImport> => {
    const result = await mutate({
      variables: {
        id: args.id,
        input: {
          mode: args.mode,
          shiftKind: args.shiftKind,
          shiftTo: args.shiftTo?.toISOString(),
          wholeDays: args.wholeDays,
          parentId: args.parentId,
        },
      },
    }).catch(rethrowAsApiError);
    if (!result.data) throw new ApiError("UNKNOWN");

    return toIncidentImport(result.data.confirmIncidentImport);
  };

  return [confirm, stateOf(loading, error)];
}

export function useDiscardImport(): CommandHook<{ id: string }> {
  const [mutate, { loading, error }] = useMutation(DISCARD_INCIDENT_IMPORT);

  const discard = async ({ id }: { id: string }): Promise<void> => {
    await mutate({ variables: { id } }).catch(rethrowAsApiError);
  };

  return [discard, stateOf(loading, error)];
}

export interface UploadImportArgs {
  id: string;
  file: Blob;
}

export interface UploadState extends CommandState {
  /** Bytes uploaded so far. */
  uploaded: number;
}

/**
 * Uploads the bundle in chunks that can be resumed, and reports the progress. This is a plain
 * HTTP request, not GraphQL: the file is too large for a query and needs a progress bar.
 */
export function useUploadImport(): [(args: UploadImportArgs) => Promise<void>, UploadState] {
  const [state, setState] = useState<UploadState>({
    loading: false,
    error: undefined,
    uploaded: 0,
  });

  const upload = async ({ id, file }: UploadImportArgs): Promise<void> => {
    setState({ loading: true, error: undefined, uploaded: 0 });

    try {
      await uploadBundle(id, file, (uploaded) => setState((s) => ({ ...s, uploaded })));
      setState((s) => ({ ...s, loading: false }));
    } catch (e) {
      const error = e instanceof ApiError ? e : new ApiError("UNKNOWN");
      setState((s) => ({ ...s, loading: false, error }));
      throw error;
    }
  };

  return [upload, state];
}
