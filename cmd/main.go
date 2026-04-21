package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/config"
	"remconnect/delivery/controller"
	"remconnect/delivery/router"
	"remconnect/infrastructure/database"
	"remconnect/repository"
	"remconnect/usecase"
)

func main() {
	seedFlag := flag.Bool("seed", false, "Seed the database with demo data, then exit")
	flag.Parse()

	cfg := config.Load()
	ctx := context.Background()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	// ── Seed mode ─────────────────────────────────────────────────────────────
	if *seedFlag {
		if err := seedDatabase(ctx, pool); err != nil {
			log.Fatalf("seed failed: %v", err)
		}
		fmt.Println("✅ Seed complete")
		return
	}

	// ── Repositories ──────────────────────────────────────────────────────────
	candidateRepo  := repository.NewCandidateRepo(pool)
	assessmentRepo := repository.NewAssessmentRepo(pool)
	trackRepo      := repository.NewTrackRepo(pool)
	enrollmentRepo := repository.NewEnrollmentRepo(pool)
	certRepo       := repository.NewCertificateRepo(pool)
	eventRepo      := repository.NewEventRepo(pool)

	// ── Usecases ──────────────────────────────────────────────────────────────
	eventUsecase := usecase.NewEventUsecase(eventRepo)

	certUsecase := usecase.NewCertificateUsecase(
		certRepo, candidateRepo, trackRepo, eventUsecase,
	)
	assessmentUsecase := usecase.NewAssessmentUsecase(
		assessmentRepo, candidateRepo, eventUsecase, pool,
	)
	enrollmentUsecase := usecase.NewEnrollmentUsecase(
		enrollmentRepo, trackRepo, candidateRepo, assessmentRepo,
		certUsecase, eventUsecase, pool,
	)
	candidateUsecase := usecase.NewCandidateUsecase(
		candidateRepo, assessmentRepo, enrollmentRepo, trackRepo, eventRepo,
	)

	// ── Controllers ───────────────────────────────────────────────────────────
	assessCtrl := controller.NewAssessmentController(assessmentUsecase)
	enrollCtrl := controller.NewEnrollmentController(enrollmentUsecase)
	certCtrl   := controller.NewCertificateController(certUsecase)
	candCtrl   := controller.NewCandidateController(candidateUsecase)

	// ── Gin engine ────────────────────────────────────────────────────────────
	r := gin.Default()
	r.SetFuncMap(template.FuncMap{
		"progressPct": func(completed, total int) int {
			if total == 0 {
				return 0
			}
			return (completed * 100) / total
		},
		"deref": func(b *bool) bool {
			if b == nil {
				return false
			}
			return *b
		},
		"mulf": func(f *float64, mult float64) string {
			if f == nil {
				return "0"
			}
			return fmt.Sprintf("%.0f", *f*mult)
		},
	})
	r.LoadHTMLGlob("templates/*")
	router.Setup(r, assessCtrl, enrollCtrl, certCtrl, candCtrl)

	log.Printf("🚀 RemConnect API running on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// seedDatabase inserts demo candidates, assessment, track and courses.
// Safe to call repeatedly — duplicate runs will fail fast on unique constraints.
func seedDatabase(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var alemUID, bereketID string
	if err = tx.QueryRow(ctx,
		`INSERT INTO candidates (name,status) VALUES ('Alemu Tadesse','assessment_pending') RETURNING id`).
		Scan(&alemUID); err != nil {
		return fmt.Errorf("insert Alemu: %w", err)
	}
	if err = tx.QueryRow(ctx,
		`INSERT INTO candidates (name,status) VALUES ('Bereket Haile','assessment_pending') RETURNING id`).
		Scan(&bereketID); err != nil {
		return fmt.Errorf("insert Bereket: %w", err)
	}

	var assessID string
	if err = tx.QueryRow(ctx,
		`INSERT INTO assessments (title,passing_threshold,time_limit_seconds)
		 VALUES ('English Proficiency Assessment',0.70,600) RETURNING id`).
		Scan(&assessID); err != nil {
		return fmt.Errorf("insert assessment: %w", err)
	}

	questions := []struct {
		prompt  string
		choices []string
		answer  string
		order   int
	}{
		{"Which sentence is grammatically correct?",
			[]string{"A) She don't know.", "B) She doesn't know.", "C) She not know.", "D) She knowing."}, "B", 1},
		{"A client says they are upset about a delay. Best first response?",
			[]string{"A) Blame another team.", "B) Acknowledge and apologize.", "C) Transfer immediately.", "D) Ask them to call back."}, "B", 2},
		{"What does ETA stand for in business?",
			[]string{"A) Expected Transfer Amount", "B) Estimated Time of Arrival", "C) Early Task Authorization", "D) Electronic Task Assignment"}, "B", 3},
		{"Choose the correct spelling:",
			[]string{"A) Accomodation", "B) Acommodation", "C) Accommodation", "D) Acomodation"}, "C", 4},
		{"Most professional way to end a customer call?",
			[]string{"A) Okay, bye.", "B) Is there anything else I can help you with?", "C) That's all I know.", "D) Check online."}, "B", 5},
	}
	for _, q := range questions {
		choices, _ := json.Marshal(q.choices)
		if _, err = tx.Exec(ctx,
			`INSERT INTO questions (assessment_id,prompt,choices,correct_answer,sequence_order)
			 VALUES ($1,$2,$3,$4,$5)`,
			assessID, q.prompt, choices, q.answer, q.order); err != nil {
			return fmt.Errorf("insert question %d: %w", q.order, err)
		}
	}

	var trackID string
	if err = tx.QueryRow(ctx,
		`INSERT INTO learning_tracks (title,description,prereq_assessment_id)
		 VALUES ('Voice Agent Certification Track','Certification track for voice BPO agents',$1) RETURNING id`,
		assessID).Scan(&trackID); err != nil {
		return fmt.Errorf("insert track: %w", err)
	}

	for i, title := range []string{"Voice Fundamentals", "De-escalation Techniques", "Client Communication"} {
		if _, err = tx.Exec(ctx,
			`INSERT INTO courses (track_id,title,sequence_order) VALUES ($1,$2,$3)`,
			trackID, title, i+1); err != nil {
			return fmt.Errorf("insert course %q: %w", title, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	fmt.Printf("  Candidates: Alemu (%s), Bereket (%s)\n", alemUID, bereketID)
	fmt.Printf("  Assessment: English Proficiency (%s)\n", assessID)
	fmt.Printf("  Track: Voice Agent Certification Track (%s)\n", trackID)
	fmt.Printf("  Courses: 3 seeded\n")
	return nil
}
