-- +goose Up
-- The tours of the UI a user has completed: one row per user and tour, with the newest version of the
-- tour completed, so a tour is shown once and again when a newer version of it comes out.
-- Keyed on the OIDC subject, with a foreign key to users: a user's completions go with the user.
-- With --insecure-local-auth the server writes the local user into users at startup.
CREATE TABLE public.user_tour_completions (
    sub          text        NOT NULL REFERENCES public.users (sub) ON DELETE CASCADE,
    tour_id      text        NOT NULL CHECK (tour_id <> ''),
    version      integer     NOT NULL CHECK (version >= 1),
    completed_at timestamptz NOT NULL,
    PRIMARY KEY (sub, tour_id)
);

-- +goose Down
DROP TABLE IF EXISTS public.user_tour_completions;
