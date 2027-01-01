package service

import (
	"context"
	sqllib "database/sql"
	"os"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	sqlite "modernc.org/sqlite"

	"go-wind-erp/app/core/service/internal/data/ent"
	_ "go-wind-erp/app/core/service/internal/data/ent/runtime"
	appViewer "go-wind-erp/pkg/entgo/viewer"
)

func newCoreTestEnv(t *testing.T) (context.Context, *bootstrap.Context, *entCrud.EntClient[*ent.Client]) {
	t.Helper()

	connector, err := sqlite.NewConnector("file:" + t.Name() + "?mode=memory&cache=shared&_fk=1")
	require.NoError(t, err)
	db := sqllib.OpenDB(connector)
	db.SetMaxOpenConns(1)
	drv := entsql.OpenDB(dialect.SQLite, db)
	client := ent.NewClient(ent.Driver(drv))
	t.Cleanup(func() { _ = client.Close() })

	ctx := appViewer.NewSystemViewerContext(context.Background())
	require.NoError(t, client.Schema.Create(ctx))

	bctx := bootstrap.NewContextWithParam(nil, nil, nil, log.NewStdLogger(os.Stderr))
	ec := entCrud.NewEntClient(client, drv)
	return ctx, bctx, ec
}
