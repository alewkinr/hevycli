# hevycli request payloads

Files passed with `--file` must match these shapes exactly. They mirror the request structs in `internal/api/types.go`.

## Contents

- Workout create / update
- Routine create / update
- Sets: types and fields per exercise type
- Custom exercise
- Converting a `workout get` response into an update payload
- Routine updates

## Workout create / update

```json
{
  "workout": {
    "title": "Push Day",
    "description": "optional",
    "start_time": "2025-03-01T18:00:00Z",
    "end_time": "2025-03-01T19:05:00Z",
    "is_private": false,
    "exercises": [
      {
        "exercise_template_id": "79D0BB3A",
        "superset_id": null,
        "notes": "optional",
        "sets": [
          {"type": "warmup", "weight_kg": 60, "reps": 10},
          {"type": "normal", "weight_kg": 100, "reps": 8, "rpe": 8}
        ]
      }
    ]
  }
}
```

- `title`, `start_time`, `end_time`, `exercises` are required. Times are RFC 3339; use the user's timezone offset if known (`2025-03-01T18:00:00-08:00`) rather than guessing UTC.
- `is_private` is create-only (also settable with `--private`). `--title` overrides the file's title.
- `update` takes the same shape minus `is_private`, and replaces the whole workout.
- Exercises that share the same integer `superset_id` are a superset. Omit it otherwise.

## Routine create / update

```json
{
  "routine": {
    "title": "Upper A",
    "folder_id": 123456,
    "notes": "optional",
    "exercises": [
      {
        "exercise_template_id": "79D0BB3A",
        "rest_seconds": 120,
        "notes": "optional",
        "sets": [
          {"type": "normal", "weight_kg": 80, "rep_range": {"start": 6, "end": 8}},
          {"type": "normal", "weight_kg": 80, "reps": 8}
        ]
      }
    ]
  }
}
```

- `folder_id` is a number (or omit / `null` for no folder). `--folder <id>` overrides it.
- Routine sets have no `rpe`; they may use `rep_range` instead of `reps`.
- `update` takes `title`, `notes`, `exercises` (no `folder_id`) and replaces the whole routine.

## Sets

`type` is one of `normal`, `warmup`, `dropset`, `failure`.

Which value fields to fill depends on the template's exercise type (see `exercise get <id> -o json` → `type`):

| Exercise type | Fields |
|---|---|
| `weight_reps` | `weight_kg`, `reps` |
| `reps_only` | `reps` |
| `bodyweight_reps` | `reps` (optionally `weight_kg` for added load) |
| `bodyweight_assisted_reps` | `weight_kg` (assistance), `reps` |
| `duration` | `duration_seconds` |
| `weight_duration` | `weight_kg`, `duration_seconds` |
| `distance_duration` | `distance_meters` (integer), `duration_seconds` |
| `short_distance_weight` | `distance_meters`, `weight_kg` |

Optional on workout sets: `rpe` (6–10, half steps), `custom_metric`.

Units: `weight_kg` is kilograms even for imperial users. 225 lb → 102.06 kg. Round to two decimals.

## Custom exercise

Flags are usually easier than a file:

```bash
hevycli exercise create --title "Cable Fly (Low to High)" --type weight_reps \
  --muscle chest --equipment machine -o json
```

File form: `{"exercise": {"title": "...", "exercise_type": "weight_reps", "muscle_group": "chest", "equipment_category": "machine", "other_muscles": ["shoulders"]}}`.

Muscle groups: chest, shoulders, biceps, triceps, forearms, lats, upper_back, traps, lower_back, abdominals, quadriceps, hamstrings, glutes, calves, abductors, adductors, cardio, neck, full_body, other.
Equipment: none, barbell, dumbbell, kettlebell, machine, plate, resistance_band, suspension, other.

Search first - creating a duplicate of a built-in exercise splits the user's history.

## Converting a `workout get` response into an update payload

`workout get -o json` returns read-only fields that the update does not accept: `id`, `created_at`, `updated_at`, exercise `index` and `title`, set `index`. The recipe below removes them, removes null values, rounds `distance_meters` to a whole number, and wraps the result.

Before you use it, check these limits:

- `workout get` does not return `custom_metric`. The update deletes any custom metric values. Warn the user if the workout has exercises that use them.
- The update replaces the full workout. Any exercise that is not in the file is deleted.

```bash
id=<workout-id>
src=$(mktemp); out=$(mktemp)
hevycli workout get "$id" -o json > "$src"
jq '{workout: {
      title, description, start_time, end_time,
      exercises: [.exercises[] | {
        exercise_template_id, superset_id, notes,
        sets: [.sets[] | del(.index)
               | if .distance_meters then .distance_meters |= round else . end
               | with_entries(select(.value != null))]
      } | with_entries(select(.value != null))]
    } | with_entries(select(.value != null))}' "$src" > "$out"
```

Then:

1. Edit `$out`.
2. Show the user the change and get approval.
3. Run `hevycli workout update "$id" --file "$out" -o json`.

## Routine updates

Do not build a routine update from `routine get`. Its output does not include routine `notes`, `rest_seconds`, `rep_range` or `custom_metric`. An update built from it deletes those values.

Use one of these sources instead:

1. A full routine payload that you wrote earlier in this session.
2. A new full payload. Ask the user for every exercise, set, rest time and note.
3. The Hevy app. Ask the user to make the change there.

An update payload has `title`, `notes` and `exercises`. It does not accept `folder_id`.
