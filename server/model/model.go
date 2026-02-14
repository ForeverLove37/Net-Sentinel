package model

import (
	"time"

	"gorm.io/gorm"
)

type Node struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	Host      string         `json:"host" gorm:"not null"`
	Port      int            `json:"port" gorm:"default:0"`
	SortOrder int            `json:"sort_order" gorm:"default:0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type PingResult struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	NodeID     uint      `json:"node_id" gorm:"index;not null"`
	CheckType  string    `json:"check_type" gorm:"not null;default:'icmp'"` // icmp or tcp
	Latency    float64   `json:"latency"`
	PacketLoss float64   `json:"packet_loss"`
	Status     bool      `json:"status"`
	CreatedAt  time.Time `json:"created_at" gorm:"index"`
}
