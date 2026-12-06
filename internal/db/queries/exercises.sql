-- name: CreateExercises :one
INSERT INTO exercises(id, user_id, exercise_name, target_muscles, equipment, difficulty_level, description, created_at, updated_at)
VALUES(
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9
)
RETURNING *;

-- name: GetExerciseFromID :one
SELECT * FROM exercises
WHERE id = $1;

-- name: GetExerciseFromName :one
SELECT * FROM exercises
WHERE exercise_name = $1;

-- name: GetExercisesFromUser :many
SELECT * FROM exercises
WHERE user_id = $1;

-- name: GetExercisesByMuscles :many
SELECT *
FROM exercises
WHERE target_muscles && $1::text[] AND (user_id IS NULL OR user_id = $2);

-- name: GetSameMuscleExercises :many
SELECT * FROM exercises
WHERE $1 = ANY(target_muscles) AND (user_id IS NULL OR user_id = $2);

-- name: GetSameEquipmentExercises :many
SELECT * FROM exercises
WHERE equipment = $1 AND (user_id IS NULL OR user_id = $2);

-- name: GetSameDifficultyExercises :many
SELECT * FROM exercises
WHERE difficulty_level = $1 AND (user_id IS NULL OR user_id = $2);

-- name: ListAvailableExercises :many
SELECT * FROM exercises
WHERE user_id IS NULL OR user_id = $1
ORDER BY exercise_name;

-- name: UpdateExercise :one
UPDATE exercises
SET exercise_name = $1,
    target_muscles = $2,
    equipment = $3,
    difficulty_level = $4,
    description = $5,
    updated_at = NOW()
WHERE id = $6 AND user_id = $7
RETURNING *;

-- name: DeleteUnusedExerciseByID :execrows
DELETE FROM exercises AS e
WHERE e.id = $1
  AND e.user_id = $2
  AND NOT EXISTS (
      SELECT 1
      FROM workout_exercises AS we
      WHERE we.exercise_id = e.id
  );

-- name: SearchExercises :many
SELECT * FROM exercises
WHERE ($1::text = '' OR difficulty_level = $1)
AND ($2::text = '' OR equipment = $2)
AND ($3::text[] IS NULL OR cardinality($3::text[]) = 0 OR target_muscles && $3::text[])
ORDER BY exercise_name, id
LIMIT sqlc.arg('limit')::bigint OFFSET sqlc.arg('offset')::bigint;
