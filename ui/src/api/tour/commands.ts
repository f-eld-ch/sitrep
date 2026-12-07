import { useMutation } from "@apollo/client/react";
import type { TourCompletion } from "types";
import { ApiError, apiErrorFromApolloError, rethrowAsApiError } from "../errors";
import type { CommandHook, CommandState } from "../result";
import { LIST_TOUR_COMPLETIONS, RECORD_TOUR_COMPLETION } from "./documents";
import { toTourCompletion } from "./mapper";

export interface RecordTourCompletionArgs {
  tourId: string;
  version: number;
}

function commandState(loading: boolean, error: { message: string } | undefined): CommandState {
  return { loading, error: error ? apiErrorFromApolloError(error) : undefined };
}

/**
 * Records that the user completed a version of a tour and returns the completion as the server
 * stored it, which may be an earlier one. The cached list of completions takes it in place of the
 * tour's previous entry.
 */
export function useRecordTourCompletion(): CommandHook<RecordTourCompletionArgs, TourCompletion> {
  const [mutate, result] = useMutation(RECORD_TOUR_COMPLETION);
  const record = async (args: RecordTourCompletionArgs): Promise<TourCompletion> => {
    const response = await mutate({
      variables: args,
      update(cache, { data }) {
        const completion = data?.recordTourCompletion;
        if (!completion) return;
        const cached = cache.readQuery({ query: LIST_TOUR_COMPLETIONS });
        if (!cached) return;
        const others = cached.tourCompletions.filter((c) => c.tourId !== completion.tourId);
        cache.writeQuery({
          query: LIST_TOUR_COMPLETIONS,
          data: { tourCompletions: [...others, completion] },
        });
      },
    }).catch(rethrowAsApiError);
    if (!response.data) throw new ApiError("UNKNOWN");

    return toTourCompletion(response.data.recordTourCompletion);
  };
  return [record, commandState(result.loading, result.error)];
}
