package monitor

import (
	"log"
	"net-sentinel/model"
	"sync"
	"time"

	"gorm.io/gorm"
)

type Scheduler struct {
	db      *gorm.DB
	mu      sync.Mutex
	running bool
}

func NewScheduler(db *gorm.DB) *Scheduler {
	return &Scheduler{db: db}
}

func (s *Scheduler) Start() {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			s.RunAll()
		}
	}()

	go s.cleanup()
}

func (s *Scheduler) RunAll() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	var nodes []model.Node
	if err := s.db.Find(&nodes).Error; err != nil {
		log.Printf("failed to fetch nodes: %v", err)
		return
	}

	var wg sync.WaitGroup
	results := make(chan model.PingResult, len(nodes)*2)

	for i := range nodes {
		wg.Add(1)
		go func(node model.Node) {
			defer wg.Done()
			for _, r := range CheckNode(&node) {
				results <- r
			}
		}(nodes[i])
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if err := s.db.Create(&r).Error; err != nil {
			log.Printf("failed to save result for node %d: %v", r.NodeID, err)
		}
	}
}

func (s *Scheduler) cleanup() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().Add(-24 * time.Hour)
		s.db.Where("created_at < ?", cutoff).Delete(&model.PingResult{})
		log.Println("cleaned up old ping results")
	}
}
