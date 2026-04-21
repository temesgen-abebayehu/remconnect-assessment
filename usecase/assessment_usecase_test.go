package usecase_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"remconnect/repository"
	"remconnect/usecase"
)


// ─── Test 1: Cooldown Enforcement ────────────────────────────────────────────


func TestCooldownEnforcement(t *testing.T) {
	pool := getTestPool(t)
	ctx := context.Background()
	truncateTables(t, pool)

	// ── Seed: candidate + assessment ─────────────────────────────────────────
	var candIDStr, assessIDStr string
	err := pool.QueryRow(ctx,
		`INSERT INTO candidates (name, status) VALUES ('TestAlemu', 'assessment_pending') RETURNING id`).
		Scan(&candIDStr)
	if err != nil {
		t.Fatalf("seed candidate: %v", err)
	}
	err = pool.QueryRow(ctx,
		`INSERT INTO assessments (title, passing_threshold, time_limit_seconds)
		 VALUES ('Test Assessment', 0.70, 600) RETURNING id`).
		Scan(&assessIDStr)
	if err != nil {
		t.Fatalf("seed assessment: %v", err)
	}

	choices, _ := json.Marshal([]string{"A) Cat", "B) Dog", "C) Fish", "D) Bird"})
	_, err = pool.Exec(ctx,
		`INSERT INTO questions (assessment_id, prompt, choices, correct_answer, sequence_order)
		 VALUES ($1, 'Which is a mammal?', $2, 'B', 1)`, assessIDStr, choices)
	if err != nil {
		t.Fatalf("seed question: %v", err)
	}

	candID, _ := uuid.Parse(candIDStr)
	assessID, _ := uuid.Parse(assessIDStr)

	// ── Wire usecase ─────────────────────────────────────────────────────────
	candidateRepo := repository.NewCandidateRepo(pool)
	assessmentRepo := repository.NewAssessmentRepo(pool)
	eventRepo := repository.NewEventRepo(pool)
	eventUsecase := usecase.NewEventUsecase(eventRepo)
	au := usecase.NewAssessmentUsecase(assessmentRepo, candidateRepo, eventUsecase, pool)

	// ── Step 1: Start and fail the assessment (score = 0/1 = 0% < 70%) ──────
	startResult, err := au.StartAssessment(ctx, assessID, candID)
	if err != nil {
		t.Fatalf("start assessment: %v", err)
	}
	attemptID := startResult.AttemptID

	// Submit wrong answer to trigger failure
	_, err = au.SubmitAssessment(ctx, assessID, candID, attemptID, map[string]string{
		startResult.Questions[0].ID.String(): "A", // wrong answer
	})
	if err != nil {
		t.Fatalf("submit assessment: %v", err)
	}

	// ── Step 2: Immediately try to start again → MUST be rejected ────────────
	_, err = au.StartAssessment(ctx, assessID, candID)
	if err == nil {
		t.Fatal("expected cooldown error but got nil — cooldown enforcement FAILED")
	}
	t.Logf("✓ Cooldown correctly blocked: %v", err)

	// ── Step 3: Manually expire cooldown in DB ────────────────────────────────
	_, err = pool.Exec(ctx,
		`UPDATE candidates SET cooldown_until = $1 WHERE id = $2`,
		time.Now().Add(-1*time.Second), candID)
	if err != nil {
		t.Fatalf("expire cooldown: %v", err)
	}

	// ── Step 4: Start again → MUST succeed ───────────────────────────────────
	startResult2, err := au.StartAssessment(ctx, assessID, candID)
	if err != nil {
		t.Fatalf("expected success after cooldown expired, got: %v", err)
	}
	if startResult2.AttemptID == uuid.Nil {
		t.Fatal("expected valid attempt ID after cooldown, got nil UUID")
	}
	t.Logf("✓ Attempt allowed after cooldown: attempt=%s", startResult2.AttemptID)
}
