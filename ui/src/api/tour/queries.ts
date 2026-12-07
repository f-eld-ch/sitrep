import { useQuery } from "@apollo/client/react";
import type { TourCompletion } from "types";
import { apiErrorFromApolloError } from "../errors";
import type { QueryResult } from "../result";
import { LIST_TOUR_COMPLETIONS } from "./documents";
import { toTourCompletion } from "./mapper";

export interface TourCompletionsData {
  completions: TourCompletion[];
}

/** The tours the user has completed. Not polled: only the user's own completions change it. */
export function useTourCompletions(): QueryResult<TourCompletionsData> {
  const { loading, error, data, refetch } = useQuery(LIST_TOUR_COMPLETIONS);
  const refresh = () => void refetch();
  if (loading && !data) {
    return { status: "loading", data: undefined, error: undefined, isRefreshing: false, refresh };
  }
  if (error) {
    return {
      status: "error",
      data: data ? { completions: data.tourCompletions.map(toTourCompletion) } : undefined,
      error: apiErrorFromApolloError(error),
      isRefreshing: loading,
      refresh,
    };
  }
  return {
    status: "ready",
    data: { completions: (data?.tourCompletions ?? []).map(toTourCompletion) },
    error: undefined,
    isRefreshing: loading,
    refresh,
  };
}
