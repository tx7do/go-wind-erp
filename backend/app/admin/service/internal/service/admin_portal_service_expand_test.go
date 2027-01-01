package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"

	permissionV1 "go-wind-erp/api/gen/go/permission/service/v1"
)

type stubMenuServiceClient struct {
	permissionV1.MenuServiceClient
	items []*permissionV1.Menu
	err   error
}

func (s *stubMenuServiceClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &permissionV1.ListMenuResponse{Items: s.items}, nil
}

func TestExpandMenuAncestorIDs(t *testing.T) {
	menu := func(id, parent int64) *permissionV1.Menu {
		return &permissionV1.Menu{Id: trans.Ptr(id), ParentId: trans.Ptr(parent)}
	}

	t.Run("empty input returns empty", func(t *testing.T) {
		s := &AdminPortalService{menuServiceClient: &stubMenuServiceClient{}}
		got, err := s.expandMenuAncestorIDs(context.Background(), nil)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("leaf binding expands parent and grandparent", func(t *testing.T) {
		s := &AdminPortalService{
			menuServiceClient: &stubMenuServiceClient{
				items: []*permissionV1.Menu{
					menu(1, 0),
					menu(2, 1),
					menu(3, 2),
					menu(4, 0), // unrelated
				},
			},
		}
		got, err := s.expandMenuAncestorIDs(context.Background(), []int64{3})
		require.NoError(t, err)
		assert.ElementsMatch(t, []int64{1, 2, 3}, got)
	})

	t.Run("cycle terminates without infinite loop", func(t *testing.T) {
		s := &AdminPortalService{
			menuServiceClient: &stubMenuServiceClient{
				items: []*permissionV1.Menu{
					menu(10, 11),
					menu(11, 10),
				},
			},
		}
		got, err := s.expandMenuAncestorIDs(context.Background(), []int64{10})
		require.NoError(t, err)
		assert.ElementsMatch(t, []int64{10, 11}, got)
	})

	t.Run("upstream error propagates", func(t *testing.T) {
		s := &AdminPortalService{
			menuServiceClient: &stubMenuServiceClient{err: errors.New("rpc down")},
		}
		_, err := s.expandMenuAncestorIDs(context.Background(), []int64{1})
		assert.Error(t, err)
	})
}
