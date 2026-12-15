package audit

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type eventBody struct {
	ID            uuid.UUID      `json:"id"`
	OccurredAt    time.Time      `json:"occurredAt"`
	Action        string         `json:"action"        doc:"subject.verb, such as author.reveal"`
	ActorLabel    string         `json:"actorLabel"    doc:"The admin's address; empty for the command line"`
	ResourceType  string         `json:"resourceType"`
	ResourceID    string         `json:"resourceId"`
	ResourceLabel string         `json:"resourceLabel" doc:"The resource as people read it at that moment"`
	Details       map[string]any `json:"details"       doc:"The action's own fields, such as the reason of a look"`
}

type listOutput struct {
	Body struct {
		Items      []eventBody `json:"items"`
		NextCursor string      `json:"nextCursor,omitempty"`
	}
}

// RegisterAdminOperations adds the module's admin operations to admin.
func RegisterAdminOperations(admin huma.API, s *Service) {
	huma.Register(admin, huma.Operation{
		OperationID: "listAuditEvents", Method: http.MethodGet, Path: "/audit-events",
		Summary: "One page of what admins did, the latest first",
	}, func(ctx context.Context, in *struct {
		Cursor string `query:"cursor" maxLength:"40"`
		Limit  int    `query:"limit"  minimum:"1" maximum:"100" default:"50"`
	},
	) (*listOutput, error) {
		p, err := s.List(ctx, in.Cursor, in.Limit)
		if err != nil {
			return nil, err
		}

		out := &listOutput{}
		out.Body.NextCursor = p.NextCursor
		out.Body.Items = make([]eventBody, 0, len(p.Items))

		for _, e := range p.Items {
			out.Body.Items = append(out.Body.Items, eventBody(e))
		}

		return out, nil
	})
}
