/** The newest version of a tour of the UI that the user has completed, and when. */
export interface TourCompletion {
  tourId: string;
  version: number;
  completedAt: Date;
}
