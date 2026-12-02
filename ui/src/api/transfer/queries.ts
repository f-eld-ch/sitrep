import { useQuery } from "@apollo/client/react";
import type { IncidentImport } from "types";
import { apiErrorFromApolloError } from "../errors";
import type { QueryResult } from "../result";
import { INCIDENT_IMPORT_STATUS } from "./documents";
import { toIncidentImport } from "./mapper";

/** Progress of an import. Polls every second while `poll` is true, which is while it runs. */
export function useImportStatus(
  id: string | undefined,
  poll: boolean,
): QueryResult<{ import: IncidentImport }> {
  const { loading, error, data, refetch } = useQuery(INCIDENT_IMPORT_STATUS, {
    variables: { id: id ?? "" },
    skip: !id,
    pollInterval: poll ? 1000 : 0,
    fetchPolicy: "network-only",
  });

  const refresh = () => void refetch();

  const mapped = data ? { import: toIncidentImport(data.incidentImportStatus) } : undefined;

  if (!id || (!mapped && !error)) {
    return { status: "loading", data: undefined, error: undefined, isRefreshing: false, refresh };
  }

  if (error) {
    return {
      status: "error",
      data: mapped,
      error: apiErrorFromApolloError(error),
      isRefreshing: false,
      refresh,
    };
  }

  return {
    status: "ready",
    data: mapped!,
    error: undefined,
    isRefreshing: loading,
    refresh,
  };
}
