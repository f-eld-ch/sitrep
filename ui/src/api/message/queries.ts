import { useQuery } from "@apollo/client/react";
import { useMemo } from "react";
import type { Division, Message } from "types";
import { ApiError, apiErrorFromApolloError } from "../errors";
import type { QueryResult } from "../result";
import { toDivision, toMessage } from "./mapper";
import { GET_INCIDENT_MESSAGES, GET_MESSAGE_FOR_TRIAGE } from "./documents";

export interface IncidentMessagesData {
  messages: Message[];
  incidentDivisions: Division[];
}

/** @deprecated use useIncidentMessages */
export type JournalMessagesData = IncidentMessagesData;

export function useIncidentMessages(
  incidentId: string,
  options: { pollInterval?: number; skip?: boolean } = {},
): QueryResult<IncidentMessagesData> {
  const { loading, error, data, refetch } = useQuery(GET_INCIDENT_MESSAGES, {
    variables: { incidentId },
    skip: !incidentId || options.skip,
    pollInterval: options.pollInterval ?? 5000,
    skipPollAttempt: () => document.hidden,
  });

  const refresh = () => void refetch();

  // Converted once per response: new message objects on every render would make every row and
  // everything derived from the list look changed.
  const converted = useMemo<IncidentMessagesData>(
    () => ({
      messages: (data?.incident?.messages ?? []).map(toMessage),
      incidentDivisions: (data?.incident?.divisions ?? []).map(toDivision),
    }),
    [data],
  );

  if (!incidentId || (loading && !data)) {
    return { status: "loading", data: undefined, error: undefined, isRefreshing: false, refresh };
  }

  if (error) {
    return {
      status: "error",
      data: data?.incident ? converted : undefined,
      error: apiErrorFromApolloError(error),
      isRefreshing: false,
      refresh,
    };
  }

  return {
    status: "ready",
    data: converted,
    error: undefined,
    isRefreshing: loading,
    refresh,
  };
}

/**
 * Whether the incident has messages, without converting them. Reads the query of
 * useIncidentMessages and does not poll: it follows what other reads of it fetch.
 */
export function useHasIncidentMessages(incidentId: string): boolean {
  const { data } = useQuery(GET_INCIDENT_MESSAGES, {
    variables: { incidentId },
    skip: !incidentId,
  });

  return (data?.incident?.messages.length ?? 0) > 0;
}

/** @deprecated use useIncidentMessages */
export function useJournalMessages(incidentId: string): QueryResult<IncidentMessagesData> {
  return useIncidentMessages(incidentId);
}

export interface MessageForTriageData {
  message: Message;
  incidentDivisions: Division[];
  linkedResourceIds: string[];
  schadenplatzCasualties: {
    schadenplatzId: string;
    vermisste: number;
    tote: number;
    verletzte: number;
    obdachlose: number;
    eingeschlossene: number;
  }[];
}

export function useMessageForTriage(
  messageId: string | undefined,
  incidentId?: string,
): QueryResult<MessageForTriageData> {
  const { loading, error, data, refetch } = useQuery(GET_MESSAGE_FOR_TRIAGE, {
    variables: { messageId: messageId ?? "", incidentId: incidentId ?? "" },
    skip: !messageId,
    fetchPolicy: "cache-and-network",
    pollInterval: 10000,
  });

  const refresh = () => void refetch();

  if (!messageId || (loading && !data)) {
    return { status: "loading", data: undefined, error: undefined, isRefreshing: false, refresh };
  }

  if (error) {
    return {
      status: "error",
      data: undefined,
      error: apiErrorFromApolloError(error),
      isRefreshing: false,
      refresh,
    };
  }

  const wireMessage = data?.message;
  if (!wireMessage) {
    return {
      status: "error",
      data: undefined,
      error: new ApiError("NOT_FOUND", "Message not found"),
      isRefreshing: false,
      refresh,
    };
  }

  return {
    status: "ready",
    data: {
      message: toMessage(wireMessage),
      incidentDivisions: (data?.incident?.divisions ?? []).map(toDivision),
      linkedResourceIds: wireMessage.linkedResourceIds ?? [],
      schadenplatzCasualties: wireMessage.schadenplatzCasualties ?? [],
    },
    error: undefined,
    isRefreshing: loading,
    refresh,
  };
}
