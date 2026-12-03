-- +goose Up
ALTER TABLE exercises DROP CONSTRAINT IF EXISTS exercises_user_id_fkey;
ALTER TABLE exercises
    ADD CONSTRAINT exercises_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION delete_unused_exercises_on_user_delete()
RETURNS TRIGGER AS $$
BEGIN
    DELETE FROM exercises e
    WHERE e.user_id = OLD.id
      AND NOT EXISTS (
          SELECT 1
          FROM workout_exercises we
          JOIN workout_sessions ws ON ws.id = we.workout_session_id
          WHERE we.exercise_id = e.id
            AND ws.user_id <> OLD.id
      );
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER users_delete_unused_exercises
BEFORE DELETE ON users
FOR EACH ROW
EXECUTE FUNCTION delete_unused_exercises_on_user_delete();

-- +goose Down
DROP TRIGGER IF EXISTS users_delete_unused_exercises ON users;
DROP FUNCTION IF EXISTS delete_unused_exercises_on_user_delete();

ALTER TABLE exercises DROP CONSTRAINT IF EXISTS exercises_user_id_fkey;
ALTER TABLE exercises
    ADD CONSTRAINT exercises_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
