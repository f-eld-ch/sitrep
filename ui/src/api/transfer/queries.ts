import { useApolloClient, useQuery } from "@apollo/client/react";
import { useEffect, useRef, useState } from "react";
import type { IncidentImport } from "types";
import { apiErrorFromApolloError } from "../errors";
import { GET_INCIDENTS } from "../incident/documents";
import type { QueryResult } from "../result";
import { INCIDENT_IMPORT_STATUS } from "./documents";
import { toIncidentImport } from "./mapper";

/** The states in which the server is still working, so the status is worth polling. */
const WORKING = new Set(["IMPORTING", "PROJECTING"]);

/**
 * Progress of an import. Polls every second while `poll` is true, which is while it runs. When the
 * import turns out to be done, the incident list is fetched again: it was fetched before the
 * incident existed, and the list view would otherwise show that old copy until its next poll.
 */
export function useImportStatus(
  id: string | undefined,
  poll: boolean,
  restartKey = 0,
): QueryResult<{ import: IncidentImport }> {
  const client = useApolloClient();
  const { loading, error, data, refetch, startPolling, stopPolling } = useQuery(
    INCIDENT_IMPORT_STATUS,
    {
      variables: { id: id ?? "" },
      skip: !id,
      pollInterval: poll ? 1000 : 0,
      fetchPolicy: "network-only",
    },
  );

  const state = data?.incidentImportStatus.state;

  // A finished import stops its polling, and Apollo does not start it again by itself when the same
  // import is confirmed again to continue it. Each confirm bumps restartKey: polling starts again,
  // and what the query holds (the old failure) is not shown until a fresh answer has arrived.
  const [freshFor, setFreshFor] = useState(restartKey);
  const stale = freshFor !== restartKey;

  useEffect(() => {
    if (restartKey === 0 || !id) return;

    startPolling(1000);
    void refetch().finally(() => setFreshFor(restartKey));
  }, [restartKey, id, startPolling, refetch]);
  const wasWorking = useRef(false);

  useEffect(() => {
    if (!state) return;
    if (WORKING.has(state)) {
      wasWorking.current = true;
    } else if (state === "DONE" && wasWorking.current) {
      wasWorking.current = false;
      void client.refetchQueries({ include: [GET_INCIDENTS] });
    }

    // A finished import has nothing more to report, so stop asking.
    if (!WORKING.has(state)) stopPolling();
  }, [state, client, stopPolling]);

  const refresh = () => void refetch();

  const mapped = data ? { import: toIncidentImport(data.incidentImportStatus) } : undefined;

  if (!id || stale || (!mapped && !error)) {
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
