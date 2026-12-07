import { gql, type TypedDocumentNode } from "@apollo/client";
import type {
  ListTourCompletionsQuery,
  ListTourCompletionsQueryVariables,
  RecordTourCompletionMutation,
  RecordTourCompletionMutationVariables,
} from "gql/next";

export const LIST_TOUR_COMPLETIONS: TypedDocumentNode<
  ListTourCompletionsQuery,
  ListTourCompletionsQueryVariables
> = gql`
  query ListTourCompletions {
    tourCompletions {
      tourId
      version
      completedAt
    }
  }
`;

export const RECORD_TOUR_COMPLETION: TypedDocumentNode<
  RecordTourCompletionMutation,
  RecordTourCompletionMutationVariables
> = gql`
  mutation RecordTourCompletion($tourId: ID!, $version: Int!) {
    recordTourCompletion(tourId: $tourId, version: $version) {
      tourId
      version
      completedAt
    }
  }
`;
