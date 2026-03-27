# Achievement System Test Script

This script demonstrates the achievement and level unlock system using curl and jq.

## Prerequisites

```bash
# Install jq if not available
# Ubuntu/Debian: sudo apt-get install jq
# macOS: brew install jq
```

## Configuration

```bash
BASE_URL="http://localhost:8080"
```

---

## Step 1: Create the Racing Game

```bash
# Create a racing game
GAME_RESPONSE=$(curl -s -X POST "$BASE_URL/game" \
  -H "Content-Type: application/json" \
  -d '{"name": "Racing Game"}')

echo "Game Created:"
echo "$GAME_RESPONSE" | jq '.'

# Extract credentials
GAME_ID=$(echo "$GAME_RESPONSE" | jq -r '.id')
API_KEY=$(echo "$GAME_RESPONSE" | jq -r '.api_key')
API_SECRET=$(echo "$GAME_RESPONSE" | jq -r '.api_secret')

echo ""
echo "Game ID: $GAME_ID"
echo "API Key: $API_KEY"
echo "API Secret: $API_SECRET"
```

### Expected Response:

```json
{
  "id": 1,
  "name": "Racing Game",
  "api_key": "ghk_...",
  "api_secret": "ghs_...",
  "created_at": "2026-03-25T..."
}
```

---

## Step 2: Create a Player

```bash
# Create a player (requires auth)
PLAYER_RESPONSE=$(curl -s -X POST "$BASE_URL/player" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"username": "speedy_gonzales"}')

echo "Player Created:"
echo "$PLAYER_RESPONSE" | jq '.'

PLAYER_ID=$(echo "$PLAYER_RESPONSE" | jq -r '.id')
echo "Player ID: $PLAYER_ID"
```

### Expected Response:

```json
{
  "id": 1,
  "game_id": 1,
  "username": "speedy_gonzales",
  "created_at": "...",
  "updated_at": "...",
  "last_seen": "..."
}
```

---

## Step 3: Create Scoreboards for the Racing Game

```bash
# Create lap_time scoreboard (score in seconds, lower is better)
curl -s -X POST "$BASE_URL/scoreboard" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"name": "lap_time", "description": "Best lap time in seconds"}' | jq '.'

# Create speed scoreboard (max speed achieved)
curl -s -X POST "$BASE_URL/scoreboard" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"name": "speed", "description": "Maximum speed achieved (km/h)"}' | jq '.'

# Create accuracy scoreboard (percentage of perfect corners)
curl -s -X POST "$BASE_URL/scoreboard" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"name": "accuracy", "description": "Corner accuracy percentage"}' | jq '.'

# Create nitro_picks scoreboard (nitro power-ups collected)
curl -s -X POST "$BASE_URL/scoreboard" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"name": "nitro_picks", "description": "Nitro power-ups collected"}' | jq '.'

# Create total_score scoreboard (overall score)
curl -s -X POST "$BASE_URL/scoreboard" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"name": "total_score", "description": "Total game score"}' | jq '.'

# Create levels_completed scoreboard
curl -s -X POST "$BASE_URL/scoreboard" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"name": "levels_completed", "description": "Number of levels completed"}' | jq '.'

# Create perfect_runs scoreboard (races without errors)
curl -s -X POST "$BASE_URL/scoreboard" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"name": "perfect_runs", "description": "Races completed without errors"}' | jq '.'

echo ""
echo "All scoreboards created!"
```

### Expected Response (for each):

```json
{
  "id": 1,
  "game_id": 1,
  "name": "lap_time",
  "description": "Best lap time in seconds",
  "created_at": "..."
}
```

---

## Step 4: Create Achievements Based on Scoreboards

```bash
# Achievement 1: Speed Demon - Complete a lap in under 30 seconds
curl -s -X POST "$BASE_URL/achievement" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "name": "Speed Demon",
    "description": "Complete a lap in under 30 seconds",
    "rule": "lap_time <= 30",
    "points": 25
  }' | jq '.'

# Achievement 2: Speed Racer - Achieve speed over 200 km/h
curl -s -X POST "$BASE_URL/achievement" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "name": "Speed Racer",
    "description": "Achieve a speed over 200 km/h",
    "rule": "speed >= 200",
    "points": 20
  }' | jq '.'

# Achievement 3: Precision Driver - 90%+ corner accuracy
curl -s -X POST "$BASE_URL/achievement" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "name": "Precision Driver",
    "description": "Achieve 90% or higher corner accuracy",
    "rule": "accuracy >= 90",
    "points": 30
  }' | jq '.'

# Achievement 4: Nitro Hunter - Collect 10 nitro pickups
curl -s -X POST "$BASE_URL/achievement" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "name": "Nitro Hunter",
    "description": "Collect 10 nitro power-ups",
    "rule": "nitro_picks >= 10",
    "points": 15
  }' | jq '.'

# Achievement 5: High Scorer - Reach 5000 total score
curl -s -X POST "$BASE_URL/achievement" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "name": "High Scorer",
    "description": "Reach 5000 total points",
    "rule": "total_score >= 5000",
    "points": 40
  }' | jq '.'

# Achievement 6: Perfect Racer - Complete 5 perfect runs
curl -s -X POST "$BASE_URL/achievement" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "name": "Perfect Racer",
    "description": "Complete 5 races without errors",
    "rule": "perfect_runs >= 5",
    "points": 35
  }' | jq '.'

# Achievement 7: Combo Master - Speed Demon AND Precision Driver
curl -s -X POST "$BASE_URL/achievement" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "name": "Combo Master",
    "description": "Achieve both Speed Demon and Precision Driver",
    "rule": "lap_time <= 30 AND accuracy >= 90",
    "points": 50
  }' | jq '.'

echo ""
echo "All achievements created!"
```

### Expected Response (for each):

```json
{
  "id": 1,
  "game_id": 1,
  "name": "Speed Demon",
  "description": "Complete a lap in under 30 seconds",
  "rule": "lap_time <= 30",
  "points": 25,
  "created_at": "..."
}
```

---

## Step 5: Create Level Unlocks Based on Scoreboards

```bash
# Level 2: The Track - Requires basic speed
curl -s -X POST "$BASE_URL/level-unlock" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "level_number": 2,
    "level_name": "The Track",
    "rule": "speed >= 100",
    "description": "Achieve 100 km/h speed to unlock"
  }' | jq '.'

# Level 3: The Circuit - Requires completed first level (via levels_completed)
curl -s -X POST "$BASE_URL/level-unlock" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "level_number": 3,
    "level_name": "The Circuit",
    "rule": "levels_completed >= 1 AND lap_time <= 60",
    "description": "Complete 1 level and lap under 60s"
  }' | jq '.'

# Level 4: The Grand Prix - High performance required
curl -s -X POST "$BASE_URL/level-unlock" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "level_number": 4,
    "level_name": "The Grand Prix",
    "rule": "speed >= 180 AND accuracy >= 80 AND nitro_picks >= 5",
    "description": "Reach 180 km/h, 80% accuracy, 5 nitros"
  }' | jq '.'

# Level 5: Championship - Ultimate challenge
curl -s -X POST "$BASE_URL/level-unlock" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{
    "level_number": 5,
    "level_name": "Championship",
    "rule": "total_score >= 3000 AND perfect_runs >= 2",
    "description": "Score 3000+ and 2 perfect runs"
  }' | jq '.'

echo ""
echo "All level unlocks created!"
```

### Expected Response (for each):

```json
{
  "id": 1,
  "game_id": 1,
  "level_number": 2,
  "level_name": "The Track",
  "rule": "speed >= 100",
  "description": "Achieve 100 km/h speed to unlock",
  "created_at": "..."
}
```

---

## Step 6: Initial Score Setup and First Check

```bash
echo "=== Initial State: No scores set ==="
echo ""

# Check achievements (should have none)
echo "Checking achievements (expect 0 new):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'

echo ""
echo "Checking level unlocks (expect 0 new):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-levels" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'
```

### Expected Response:

```json
{
  "new_achievements": [],
  "all_achievements": [],
  "total_points": 0
}
```

---

## Step 7: Set Speed Score to 150 km/h

```bash
echo "=== Step 7: Setting speed = 150 km/h ==="
echo ""

# Get speed scoreboard ID
SPEED_SCOREBOARD_ID=$(curl -s -X GET "$BASE_URL/scoreboards" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq -r '.[] | select(.name=="speed") | .id')

echo "Speed Scoreboard ID: $SPEED_SCOREBOARD_ID"

# Create initial speed score
curl -s -X POST "$BASE_URL/scoreboard/$SPEED_SCOREBOARD_ID/score" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d "{\"player_id\": $PLAYER_ID, \"score\": 150}" | jq '.'

echo ""
echo "Checking achievements (expect: Speed Racer unlocked!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'

echo ""
echo "Checking level unlocks (expect: Level 2 unlocked!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-levels" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'
```

### Expected Response:

> **Note:** `speed = 150` does **not** satisfy `speed >= 200`, so **Speed Racer is NOT earned** here.
> Level 2 requires `speed >= 100` which IS satisfied.

**Achievements:**
```json
{
  "new_achievements": [],
  "all_achievements": [],
  "total_points": 0
}
```

**Level Unlocks:**
```json
{
  "newly_unlocked": [
    {
      "id": 1,
      "player_id": 1,
      "level_number": 2,
      "unlocked_at": "...",
      "level_name": "The Track"
    }
  ],
  "all_unlocked": [...],
  "next_locked": {
    "id": 2,
    "level_number": 3,
    "level_name": "The Circuit",
    "rule": "levels_completed >= 1 AND lap_time <= 60"
  }
}
```

---

## Step 8: Set Lap Time to 25 seconds (Speed Demon!)

```bash
echo "=== Step 8: Setting lap_time = 25 seconds ==="
echo ""

# Get lap_time scoreboard ID
LAP_TIME_SCOREBOARD_ID=$(curl -s -X GET "$BASE_URL/scoreboards" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq -r '.[] | select(.name=="lap_time") | .id')

echo "Lap Time Scoreboard ID: $LAP_TIME_SCOREBOARD_ID"

# Create lap time score
curl -s -X POST "$BASE_URL/scoreboard/$LAP_TIME_SCOREBOARD_ID/score" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d "{\"player_id\": $PLAYER_ID, \"score\": 25}" | jq '.'

echo ""
echo "Checking achievements (expect: Speed Demon + Combo Master unlocked!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'
```

### Expected Response:

> **Note:** `Combo Master` requires `lap_time <= 30 AND accuracy >= 90`. Accuracy is not set yet,
> so **only Speed Demon is earned** here. Combo Master will unlock in Step 9 when accuracy is set.

```json
{
  "new_achievements": [
    {
      "achievement_name": "Speed Demon",
      "points": 25
    }
  ],
  "all_achievements": [...],
  "total_points": 25
}
```

---

## Step 9: Set Accuracy to 95%

```bash
echo "=== Step 9: Setting accuracy = 95% ==="
echo ""

# Get accuracy scoreboard ID
ACCURACY_SCOREBOARD_ID=$(curl -s -X GET "$BASE_URL/scoreboards" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq -r '.[] | select(.name=="accuracy") | .id')

curl -s -X POST "$BASE_URL/scoreboard/$ACCURACY_SCOREBOARD_ID/score" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d "{\"player_id\": $PLAYER_ID, \"score\": 95}" | jq '.'

echo ""
echo "Checking achievements (expect: Precision Driver unlocked!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'
```

### Expected Response:

> **Note:** Now that `accuracy = 95` satisfies `accuracy >= 90`, both **Precision Driver** and
> **Combo Master** (`lap_time <= 30 AND accuracy >= 90`) are earned together.
> Running total: Speed Demon (25) + Precision Driver (30) + Combo Master (50) = **105**.

```json
{
  "new_achievements": [
    {
      "achievement_name": "Precision Driver",
      "points": 30
    },
    {
      "achievement_name": "Combo Master",
      "points": 50
    }
  ],
  "all_achievements": [...],
  "total_points": 105
}
```

---

## Step 10: Set Nitro Picks to 10

```bash
echo "=== Step 10: Setting nitro_picks = 10 ==="
echo ""

NITRO_SCOREBOARD_ID=$(curl -s -X GET "$BASE_URL/scoreboards" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq -r '.[] | select(.name=="nitro_picks") | .id')

curl -s -X POST "$BASE_URL/scoreboard/$NITRO_SCOREBOARD_ID/score" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d "{\"player_id\": $PLAYER_ID, \"score\": 10}" | jq '.'

echo ""
echo "Checking achievements (expect: Nitro Hunter unlocked!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'

echo ""
echo "Checking levels (expect: Level 4 unlocked - Grand Prix!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-levels" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'
```

### Expected Response:

> **Note:** Nitro Hunter earns. Running total: 25 + 30 + 50 + 15 = **120**.

```json
{
  "new_achievements": [
    {
      "achievement_name": "Nitro Hunter",
      "points": 15
    }
  ],
  "total_points": 120
}
```

**Level Unlocks:**

> **Note:** Level 4 requires `speed >= 180 AND accuracy >= 80 AND nitro_picks >= 5`.
> `speed = 150` does **not** satisfy `speed >= 180`, so **Level 4 is NOT unlocked**.

```json
{
  "newly_unlocked": [],
  "all_unlocked": [...],
  "next_locked": {
    "level_number": 3,
    "level_name": "The Circuit"
  }
}
```

---

## Step 11: Set Total Score to 6000

```bash
echo "=== Step 11: Setting total_score = 6000 ==="
echo ""

TOTAL_SCORE_ID=$(curl -s -X GET "$BASE_URL/scoreboards" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq -r '.[] | select(.name=="total_score") | .id')

curl -s -X POST "$BASE_URL/scoreboard/$TOTAL_SCORE_ID/score" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d "{\"player_id\": $PLAYER_ID, \"score\": 6000}" | jq '.'

echo ""
echo "Checking achievements (expect: High Scorer unlocked!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'
```

### Expected Response:

> Running total: 25 + 30 + 50 + 15 + 40 = **160**.

```json
{
  "new_achievements": [
    {
      "achievement_name": "High Scorer",
      "points": 40
    }
  ],
  "all_achievements": [...],
  "total_points": 160
}
```

---

## Step 12: Set Perfect Runs to 5

```bash
echo "=== Step 12: Setting perfect_runs = 5 ==="
echo ""

PERFECT_RUNS_ID=$(curl -s -X GET "$BASE_URL/scoreboards" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq -r '.[] | select(.name=="perfect_runs") | .id')

curl -s -X POST "$BASE_URL/scoreboard/$PERFECT_RUNS_ID/score" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d "{\"player_id\": $PLAYER_ID, \"score\": 5}" | jq '.'

echo ""
echo "Checking achievements (expect: Perfect Racer unlocked!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'

echo ""
echo "Checking levels (expect: Level 5 unlocked - Championship!):"
curl -s -X POST "$BASE_URL/player/$PLAYER_ID/check-levels" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'
```

### Expected Response:

> Running total: 25 + 30 + 50 + 15 + 40 + 35 = **195**.

```json
{
  "new_achievements": [
    {
      "achievement_name": "Perfect Racer",
      "points": 35
    }
  ],
  "all_achievements": [...],
  "total_points": 195
}
```

**Level Unlocks:**

> **Note:** Level 5 requires `total_score >= 3000 AND perfect_runs >= 2`.
> Both conditions are now met (total_score=6000, perfect_runs=5).
> Level 3 and Level 4 remain locked (`levels_completed` never scored; `speed=150 < 180`).
> `next_locked` is Level 3 — the lowest-numbered still-locked level.

```json
{
  "newly_unlocked": [
    {
      "level_number": 5,
      "level_name": "Championship"
    }
  ],
  "all_unlocked": [...],
  "next_locked": {
    "level_number": 3,
    "level_name": "The Circuit"
  }
}
```

---

## Step 13: View Final State

```bash
echo "=== Final State Summary ==="
echo ""

echo "=== All Achievements ==="
curl -s -X GET "$BASE_URL/achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'

echo ""
echo "=== Player's Achievements ==="
curl -s -X GET "$BASE_URL/player/$PLAYER_ID/achievements" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'

echo ""
echo "=== All Level Unlocks ==="
curl -s -X GET "$BASE_URL/level-unlocks" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'

echo ""
echo "=== Player's Unlocked Levels ==="
curl -s -X GET "$BASE_URL/player/$PLAYER_ID/levels" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.'

echo ""
echo "=== All Scores ==="
curl -s -X GET "$BASE_URL/scoreboards" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq '.[] | {name: .name, scoreboard_id: .id}' | while read line; do
  ID=$(echo "$line" | jq -r '.scoreboard_id')
  NAME=$(echo "$line" | jq -r '.name')
  SCORE=$(curl -s -X GET "$BASE_URL/scoreboard/$ID/scores" \
    -H "Authorization: Bearer $API_KEY:$API_SECRET" | jq -r ".[] | select(.player_id == $PLAYER_ID) | .score")
  echo "  $NAME: $SCORE"
done
```

### Expected Final Achievements:

> **Note:** `Speed Racer` (`speed >= 200`) is **never earned** because speed stays at 150.
> 6 out of 7 achievements are earned.

```json
[
  {"name": "Speed Demon",      "points": 25},
  {"name": "Precision Driver", "points": 30},
  {"name": "Combo Master",     "points": 50},
  {"name": "Nitro Hunter",     "points": 15},
  {"name": "High Scorer",      "points": 40},
  {"name": "Perfect Racer",    "points": 35}
]
```

**Total Points: 195**

### Expected Unlocked Levels:

> **Note:** Only Levels 2 and 5 unlock.
> - Level 3 (`levels_completed >= 1 AND lap_time <= 60`): `levels_completed` is never scored → locked.
> - Level 4 (`speed >= 180 AND accuracy >= 80 AND nitro_picks >= 5`): `speed = 150 < 180` → locked.

```json
[
  {"level_number": 2, "level_name": "The Track"},
  {"level_number": 5, "level_name": "Championship"}
]
```

---

## Step 14: Test Rule Validation

```bash
echo "=== Testing Rule Validation ==="
echo ""

# Valid rule
echo "Valid rule test:"
curl -s -X POST "$BASE_URL/rule/validate" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"rule": "speed >= 100 AND accuracy >= 80"}' | jq '.'

# Invalid rule
echo ""
echo "Invalid rule test:"
curl -s -X POST "$BASE_URL/rule/validate" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d '{"rule": "speed = 100"}' | jq '.'
```

### Expected Responses:

**Valid:**
```json
{"valid": true}
```

**Invalid:**
```json
{"valid": false, "error": "parse error: ..."}
```

---

## Step 15: Test Rule Against Player Stats

```bash
echo "=== Testing Rule Against Player Stats ==="
echo ""

# Test a rule that should pass
echo "Test rule (should pass): lap_time <= 30"
curl -s -X POST "$BASE_URL/rule/test" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d "{\"player_id\": $PLAYER_ID, \"rule\": \"lap_time <= 30\"}" | jq '.'

# Test a rule that should fail
echo ""
echo "Test rule (should fail): speed >= 500"
curl -s -X POST "$BASE_URL/rule/test" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY:$API_SECRET" \
  -d "{\"player_id\": $PLAYER_ID, \"rule\": \"speed >= 500\"}" | jq '.'
```

### Expected Responses:

**Pass:**
```json
{"passed": true, "failed_condition": "", "failure_position": -1}
```

**Fail:**
```json
{"passed": false, "failed_condition": "speed >= 500", "failure_position": 0}
```

---

## Summary

This test script demonstrates:

1. ✅ Creating a game with auto-generated API credentials
2. ✅ Creating players for the game
3. ✅ Creating multiple scoreboards (lap_time, speed, accuracy, nitro_picks, total_score, levels_completed, perfect_runs)
4. ✅ Creating achievements with rule-based conditions
5. ✅ Creating level unlocks with multi-condition rules
6. ✅ Updating scores via scoreboards
7. ✅ Checking achievements (evaluates rules, awards if met)
8. ✅ Checking level unlocks (evaluates rules, unlocks if met)
9. ✅ Rule validation and testing endpoints
10. ✅ Example achievements and level unlocks for reference

### Key API Endpoints Used:

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/game` | POST | Create game (public) |
| `/player` | POST | Create player |
| `/scoreboard` | POST | Create scoreboard |
| `/scoreboard/{id}/score` | POST | Set player score |
| `/achievement` | POST | Create achievement with rule |
| `/achievements` | GET | List all achievements |
| `/player/{id}/check-achievements` | POST | Evaluate & award achievements |
| `/player/{id}/achievements` | GET | Get player's achievements |
| `/level-unlock` | POST | Create level unlock condition |
| `/level-unlocks` | GET | List all level unlocks |
| `/player/{id}/check-levels` | POST | Evaluate & unlock levels |
| `/player/{id}/levels` | GET | Get unlocked levels |
| `/rule/validate` | POST | Validate rule syntax |
| `/rule/test` | POST | Test rule against player |
| `/examples/achievements` | GET | Get example achievements |
| `/examples/level-unlocks` | GET | Get example level unlocks |
