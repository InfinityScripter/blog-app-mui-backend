package audit

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/audit/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
)

func TestServiceRecord(t *testing.T) {
	// arrange
	repository := mocks.NewMockRepository(gomock.NewController(t))
	service := New(repository, zap.NewNop())

	ctx := requestctx.WithActor(t.Context(), &entities.Actor{ID: "admin-1", Role: entities.RoleAdmin})
	ctx = requestctx.WithMeta(ctx, requestctx.Meta{IP: "203.0.113.7", RequestID: "request-1"})
	ctx, cancel := context.WithCancel(ctx)

	var saved entities.AuditLog

	repository.EXPECT().CreateLog(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, log entities.AuditLog) error {
		saved = log

		return ctx.Err()
	})

	// act: the request ends before the write
	cancel()
	service.Record(ctx, entities.AuditEvent{Action: "post.created", TargetType: "post", TargetID: "post-1"})
	service.Wait()

	// assert
	require.Equal(t, "post.created", saved.Action)
	require.Equal(t, "admin-1", *saved.ActorID)
	require.Equal(t, "admin", *saved.ActorRole)
	require.Equal(t, "203.0.113.7", *saved.IP)
	require.Equal(t, "request-1", *saved.RequestID)
	require.NotNil(t, saved.Metadata)
}

func TestServiceRecordDoesNotFailTheAction(t *testing.T) {
	repository := mocks.NewMockRepository(gomock.NewController(t))
	repository.EXPECT().CreateLog(gomock.Any(), gomock.Any()).Return(errors.New("database is down"))

	service := New(repository, zap.NewNop())

	require.NotPanics(t, func() {
		service.Record(t.Context(), entities.AuditEvent{Action: "post.created"})
		service.Wait()
	})
}

func TestServiceGetLogsClampsPage(t *testing.T) {
	cases := []struct {
		name          string
		limit, offset int
		want          entities.AuditFilter
	}{
		{name: "defaults", want: entities.AuditFilter{Limit: 50}},
		{name: "too many", limit: 5000, offset: 10, want: entities.AuditFilter{Limit: 100, Offset: 10}},
		{name: "negative", limit: -1, offset: -5, want: entities.AuditFilter{Limit: 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repository := mocks.NewMockRepository(gomock.NewController(t))
			repository.EXPECT().GetLogs(gomock.Any(), tc.want).Return(nil, 7, nil)

			page, err := New(repository, zap.NewNop()).
				GetLogs(t.Context(), entities.AuditFilter{Limit: tc.limit, Offset: tc.offset})

			require.NoError(t, err)
			require.Equal(t, Page{Total: 7, Limit: tc.want.Limit, Offset: tc.want.Offset}, page)
		})
	}
}
