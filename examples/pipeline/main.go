// Command pipeline is a runnable demonstration of the agentpatterns package:
// an architect plans work, a central coordinator tracks progress and retries,
// and a pool of specialists executes tasks — all routed through the durable
// SQLite-backed message queue.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	agentpatterns "github.com/hairglasses-studio/agent-patterns"
)

func main() {
	dbPath := filepath.Join(os.TempDir(), "agent-patterns-example.db")
	defer os.Remove(dbPath)

	mq, err := agentpatterns.NewMessageQueue(dbPath)
	if err != nil {
		log.Fatalf("open message queue: %v", err)
	}
	defer mq.Close()

	// --- 1. Architect plans the work ---------------------------------------
	const architectID = "architect"
	specialistIDs := []string{"specialist-frontend", "specialist-backend"}

	arch, err := agentpatterns.NewArchitectPattern(architectID, specialistIDs, nil)
	if err != nil {
		log.Fatalf("new architect pattern: %v", err)
	}

	if err := arch.SetPlan([]agentpatterns.PlanStep{
		{ID: "step-1", Description: "Design the API schema", SkillTags: []string{"backend"}},
		{ID: "step-2", Description: "Build the login form", SkillTags: []string{"frontend"}},
	}); err != nil {
		log.Fatalf("set plan: %v", err)
	}

	// --- 2. Route each step to a specialist ---------------------------------
	router := agentpatterns.NewSkillRouter([]agentpatterns.Specialist{
		{SessionID: "specialist-backend", SkillTags: []string{"backend"}, Capacity: 2},
		{SessionID: "specialist-frontend", SkillTags: []string{"frontend"}, Capacity: 2},
	})

	// --- 3. Coordinator tracks assignment, retries, and abort thresholds ----
	coord := agentpatterns.NewCentralCoordinator(nil, mq, agentpatterns.DefaultErrorPolicy())

	var tasks []agentpatterns.CoordinatedTask
	for _, step := range arch.Plan() {
		tasks = append(tasks, agentpatterns.CoordinatedTask{
			ID:          step.ID,
			Description: step.Description,
		})
	}
	coord.SetPlan(tasks)

	for _, step := range arch.NextTasks() {
		match, err := router.Best(step.SkillTags)
		if err != nil {
			log.Fatalf("route %s: %v", step.ID, err)
		}

		if err := arch.AssignTask(step.ID, match.Specialist.SessionID); err != nil {
			log.Fatalf("assign %s: %v", step.ID, err)
		}
		if err := coord.AssignTask(step.ID, match.Specialist.SessionID); err != nil {
			log.Fatalf("coordinator assign %s: %v", step.ID, err)
		}

		// Send the task assignment through the durable message queue.
		env, err := agentpatterns.MarshalEnvelope(step.ID, architectID, match.Specialist.SessionID,
			agentpatterns.TaskAssignment{
				TaskID:      step.ID,
				Description: step.Description,
				SkillTags:   step.SkillTags,
			})
		if err != nil {
			log.Fatalf("marshal envelope: %v", err)
		}
		if err := mq.Send(env); err != nil {
			log.Fatalf("send envelope: %v", err)
		}
		fmt.Printf("assigned %q -> %s\n", step.Description, match.Specialist.SessionID)
	}

	// --- 4. Each specialist receives its assignment and reports back -------
	for _, specialistID := range specialistIDs {
		envs, err := mq.Receive(specialistID, 10)
		if err != nil {
			log.Fatalf("receive for %s: %v", specialistID, err)
		}
		for _, env := range envs {
			msg, err := env.DecodePayload()
			if err != nil {
				log.Fatalf("decode payload: %v", err)
			}
			assignment := msg.(*agentpatterns.TaskAssignment)
			fmt.Printf("%s executing %q\n", specialistID, assignment.Description)

			// Simulate work, then report success to both the architect
			// plan and the coordinator.
			if err := arch.CompleteTask(assignment.TaskID, "done"); err != nil {
				log.Fatalf("complete task: %v", err)
			}
			if err := coord.ReportResult(assignment.TaskID, agentpatterns.TaskResult{
				TaskID:  assignment.TaskID,
				Success: true,
				Output:  "done",
			}); err != nil {
				log.Fatalf("report result: %v", err)
			}
			if err := mq.Ack(env.QueueID); err != nil {
				log.Fatalf("ack: %v", err)
			}
		}
	}

	completed, failed, pending := coord.PlanStatus()
	fmt.Printf("\narchitect phase: %s (complete=%v)\n", arch.Phase(), arch.IsComplete())
	fmt.Printf("coordinator status: completed=%d failed=%d pending=%d aborted=%v\n",
		completed, failed, pending, coord.ShouldAbort())
}
