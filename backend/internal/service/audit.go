package service

import (
	"context"
	"encoding/json"

	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/repository"
)

type AuditService struct {
	store *repository.Store
}

type AuditEvent struct {
	ActorID    *uint64
	Action     string
	Resource   string
	ResourceID string
	IP         string
	UserAgent  string
	Detail     any
}

func NewAuditService(store *repository.Store) *AuditService {
	return &AuditService{store: store}
}

func (s *AuditService) Record(ctx context.Context, event AuditEvent) {
	detail, _ := json.Marshal(event.Detail)
	_ = s.store.WithContext(ctx).Create(&domain.AuditLog{
		ActorID:    event.ActorID,
		Action:     event.Action,
		Resource:   event.Resource,
		ResourceID: event.ResourceID,
		IP:         event.IP,
		UserAgent:  event.UserAgent,
		Detail:     string(detail),
	}).Error
}
