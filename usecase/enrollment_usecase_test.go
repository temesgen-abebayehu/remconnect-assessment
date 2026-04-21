package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/repository"
	"remconnect/domain"
	"remconnect/usecase"
)

// ─── Shared seed helper ───────────────────────────────────────────────────────

type seedResult struct {
	candID, assessID, trackID uuid.UUID
	courseIDs                 []uuid.UUID
}

func seedEnrollmentData(t *testing.T, pool *pgxpool.Pool) seedResult {
	t.Helper()
	ctx := context.Background()

	var r seedResult
	var candStr, assessStr, trackStr string

	if err := pool.QueryRow(ctx,
		`INSERT INTO candidates (name,status) VALUES ('TestBereket','assessment_pending') RETURNING id`).
		Scan(&candStr); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO assessments (title,passing_threshold,time_limit_seconds)
		 VALUES ('Engl Proficiency',0.70,600) RETURNING id`).
		Scan(&assessStr); err != nil {
		t.Fatalf("seed assessment: %v", err)
	}
	choices, _ := json.Marshal([]string{"A", "B", "C", "D"})
	if _, err := pool.Exec(ctx,
		`INSERT INTO questions (assessment_id,prompt,choices,correct_answer,sequence_order)
		 VALUES ($1,'Q1?',$2,'B',1)`, assessStr, choices); err != nil {
		t.Fatalf("seed question: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO learning_tracks (title,description,prereq_assessment_id)
		 VALUES ('Voice Agent Track','Desc',$1) RETURNING id`, assessStr).
		Scan(&trackStr); err != nil {
		t.Fatalf("seed track: %v", err)
	}

	courses := []string{"Voice Fundamentals", "De-escalation", "Client Communication"}
	for i, c := range courses {
		var cStr string
		if err := pool.QueryRow(ctx,
			`INSERT INTO courses (track_id,title,sequence_order) VALUES ($1,$2,$3) RETURNING id`,
			trackStr, c, i+1).Scan(&cStr); err != nil {
			t.Fatalf("seed course %q: %v", c, err)
		}
		id, _ := uuid.Parse(cStr)
		r.courseIDs = append(r.courseIDs, id)
	}

	r.candID, _ = uuid.Parse(candStr)
	r.assessID, _ = uuid.Parse(assessStr)
	r.trackID, _ = uuid.Parse(trackStr)
	return r
}

// ─── Test 2: Enrollment Gate ─────────────────────────────────────────────────

func TestEnrollmentGate(t *testing.T) {
	pool := getTestPool(t)
	ctx := context.Background()
	truncateTables(t, pool)

	seed := seedEnrollmentData(t, pool)

	// Wire repos + usecases
	candidateRepo := repository.NewCandidateRepo(pool)
	assessmentRepo := repository.NewAssessmentRepo(pool)
	trackRepo := repository.NewTrackRepo(pool)
	enrollmentRepo := repository.NewEnrollmentRepo(pool)
	certRepo := repository.NewCertificateRepo(pool)
	eventRepo := repository.NewEventRepo(pool)
	eventUC := usecase.NewEventUsecase(eventRepo)
	certUC := usecase.NewCertificateUsecase(certRepo, candidateRepo, trackRepo, eventUC)
	enrollUC := usecase.NewEnrollmentUsecase(
		enrollmentRepo, trackRepo, candidateRepo, assessmentRepo, certUC, eventUC, pool,
	)

	// ── Step 1: Enroll with NO passing attempt → must reject ─────────────────
	_, err := enrollUC.EnrollCandidate(ctx, seed.trackID, seed.candID)
	if err == nil {
		t.Fatal("expected ErrPrereqNotMet but got nil — gate is NOT enforced")
	}
	if !errors.Is(err, usecase.ErrPrereqNotMet) {
		t.Fatalf("expected ErrPrereqNotMet, got: %v", err)
	}
	t.Logf("✓ Gate correctly rejected unapproved candidate: %v", err)

	// Verify no enrollment was created
	enrollments, _ := enrollUC.GetCandidateEnrollments(ctx, seed.candID)
	if len(enrollments) != 0 {
		t.Fatalf("expected 0 enrollments, got %d", len(enrollments))
	}
	t.Log("✓ No enrollment record created")

	// ── Step 2: Insert a passing attempt ─────────────────────────────────────
	score := 0.8
	passed := true
	now := time.Now()
	_, err = pool.Exec(ctx,
		`INSERT INTO assessment_attempts
		 (candidate_id, assessment_id, started_at, expires_at, submitted_at, score, passed)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		seed.candID, seed.assessID, now.Add(-5*time.Minute), now.Add(5*time.Minute), &now, score, passed)
	if err != nil {
		t.Fatalf("insert passing attempt: %v", err)
	}

	// ── Step 3: Enroll again → must succeed ──────────────────────────────────
	enrollment, err := enrollUC.EnrollCandidate(ctx, seed.trackID, seed.candID)
	if err != nil {
		t.Fatalf("expected enrollment success, got: %v", err)
	}
	if enrollment.ID == uuid.Nil {
		t.Fatal("enrollment ID should not be nil")
	}
	t.Logf("✓ Enrollment created: %s", enrollment.ID)

	// Verify candidate status is now in_training
	candidate, err := candidateRepo.GetByID(ctx, seed.candID)
	if err != nil {
		t.Fatalf("get candidate: %v", err)
	}
	if candidate.Status != domain.StatusInTraining {
		t.Fatalf("expected status in_training, got: %s", candidate.Status)
	}
	t.Logf("✓ Candidate status correctly set to in_training")
}

// ─── Test 3: Certificate Issuance Atomicity ──────────────────────────────────

// failingCertUsecase is a mock that always fails on Issue.
type failingCertUsecase struct{}

func (f *failingCertUsecase) Issue(_ context.Context, _ pgx.Tx, _, _ uuid.UUID) (*domain.Certificate, error) {
	return nil, errors.New("mock: certificate storage failed")
}
func (f *failingCertUsecase) Verify(_ context.Context, _ uuid.UUID) (*domain.VerifyResult, error) {
	return nil, errors.New("not implemented in mock")
}

func TestCertificateIssuanceIsAtomic(t *testing.T) {
	pool := getTestPool(t)
	ctx := context.Background()
	truncateTables(t, pool)

	seed := seedEnrollmentData(t, pool)

	// Wire repos
	candidateRepo := repository.NewCandidateRepo(pool)
	assessmentRepo := repository.NewAssessmentRepo(pool)
	trackRepo := repository.NewTrackRepo(pool)
	enrollmentRepo := repository.NewEnrollmentRepo(pool)
	eventRepo := repository.NewEventRepo(pool)
	eventUC := usecase.NewEventUsecase(eventRepo)

	// Inject the FAILING cert usecase to simulate cert write failure
	failingCert := &failingCertUsecase{}
	enrollUC := usecase.NewEnrollmentUsecase(
		enrollmentRepo, trackRepo, candidateRepo, assessmentRepo, failingCert, eventUC, pool,
	)

	// ── Setup: give candidate a passing attempt and enroll them ──────────────
	score := 0.8
	passed := true
	now := time.Now()
	_, err := pool.Exec(ctx,
		`INSERT INTO assessment_attempts
		 (candidate_id,assessment_id,started_at,expires_at,submitted_at,score,passed)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		seed.candID, seed.assessID, now.Add(-5*time.Minute), now.Add(5*time.Minute), &now, score, passed)
	if err != nil {
		t.Fatalf("seed passing attempt: %v", err)
	}

	// Use real cert usecase for enrollment (passing the gate)
	certRepo := repository.NewCertificateRepo(pool)
	realCertUC := usecase.NewCertificateUsecase(certRepo, candidateRepo, trackRepo, eventUC)
	realEnrollUC := usecase.NewEnrollmentUsecase(
		enrollmentRepo, trackRepo, candidateRepo, assessmentRepo, realCertUC, eventUC, pool,
	)
	enrollment, err := realEnrollUC.EnrollCandidate(ctx, seed.trackID, seed.candID)
	if err != nil {
		t.Fatalf("enroll candidate: %v", err)
	}

	// ── Complete first 2 courses normally ────────────────────────────────────
	for i := 0; i < 2; i++ {
		_, err = enrollUC.CompleteCourse(ctx, enrollment.ID, seed.courseIDs[i])
		if err != nil {
			t.Fatalf("complete course %d: %v", i+1, err)
		}
	}
	t.Log("✓ Completed 2 of 3 courses")

	// ── Complete final course — cert issuance will FAIL ──────────────────────
	_, err = enrollUC.CompleteCourse(ctx, enrollment.ID, seed.courseIDs[2])
	if err == nil {
		t.Fatal("expected error from failing cert usecase, but got nil — atomicity NOT enforced")
	}
	t.Logf("✓ Final course completion correctly returned error: %v", err)

	// ── Verify: CourseCompletion for course 3 must NOT exist (rolled back) ───
	var count int
	row := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM course_completions WHERE enrollment_id=$1`, enrollment.ID)
	if err := row.Scan(&count); err != nil {
		t.Fatalf("count completions: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 course completions (not 3) after rollback, got %d", count)
	}
	t.Log("✓ CourseCompletion for course 3 was rolled back")

	// ── Verify: enrollment.completed_at still nil ────────────────────────────
	var completedAt *time.Time
	row = pool.QueryRow(ctx,
		`SELECT completed_at FROM enrollments WHERE id=$1`, enrollment.ID)
	if err := row.Scan(&completedAt); err != nil {
		t.Fatalf("query enrollment: %v", err)
	}
	if completedAt != nil {
		t.Fatalf("enrollment.completed_at should be nil after rollback, got %v", completedAt)
	}
	t.Log("✓ enrollment.completed_at is still nil")

	// ── Verify: candidate status still in_training, not certified ────────────
	candidate, err := candidateRepo.GetByID(ctx, seed.candID)
	if err != nil {
		t.Fatalf("get candidate: %v", err)
	}
	if candidate.Status == domain.StatusCertified {
		t.Fatal("candidate should NOT be certified after failed issuance, but is")
	}
	t.Logf("✓ Candidate status is %q (not certified) — full rollback confirmed", candidate.Status)

	// ── Verify: no certificate record exists ─────────────────────────────────
	var certCount int
	row = pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM certificates WHERE candidate_id=$1`, seed.candID)
	if err := row.Scan(&certCount); err != nil {
		t.Fatalf("count certs: %v", err)
	}
	if certCount != 0 {
		t.Fatalf("expected 0 certificates after rollback, got %d", certCount)
	}
	t.Log("✓ No certificate record persisted — atomicity confirmed")
}
