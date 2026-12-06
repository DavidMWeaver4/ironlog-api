-- +goose Up
CREATE INDEX idx_refresh_tokens_user_id
    ON refresh_tokens (user_id);

CREATE INDEX idx_workout_sessions_user_date_id
    ON workout_sessions (user_id, workout_date DESC, id DESC);

CREATE INDEX idx_workout_exercises_session_order
    ON workout_exercises (workout_session_id, order_index, id);

CREATE INDEX idx_workout_exercises_exercise_id
    ON workout_exercises (exercise_id);

CREATE INDEX idx_weights_and_sets_exercise_set
    ON weights_and_sets (workout_exercises_id, set_number, id);

CREATE INDEX idx_cardio_and_sets_exercise_set
    ON cardio_and_sets (workout_exercises_id, set_number, id);

CREATE INDEX idx_exercises_user_id
    ON exercises (user_id);

-- +goose Down
DROP INDEX idx_exercises_user_id;
DROP INDEX idx_cardio_and_sets_exercise_set;
DROP INDEX idx_weights_and_sets_exercise_set;
DROP INDEX idx_workout_exercises_exercise_id;
DROP INDEX idx_workout_exercises_session_order;
DROP INDEX idx_workout_sessions_user_date_id;
DROP INDEX idx_refresh_tokens_user_id;
