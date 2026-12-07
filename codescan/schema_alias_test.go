package codescan

import (
	"testing"

	"github.com/go-openapi/spec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const typeAliasesPkg = "github.com/cloudentity/go-swagger/fixtures/goparsing/typealiases"

func loadTypeAliasesPkgsCtx(t testing.TB) *scanCtx {
	sctx, err := newScanCtx(&Options{Packages: []string{typeAliasesPkg}})
	require.NoError(t, err)
	return sctx
}

func TestTypeAliasesModel(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)
	decl, ok := sctx.FindDecl(typeAliasesPkg, "AliasedFields")
	require.True(t, ok)

	models := make(map[string]spec.Schema)
	require.NoError(t, (&schemaBuilder{ctx: sctx, decl: decl}).Build(models))

	schema := models["aliasedFields"]
	assertProperty(t, &schema, "object", "raw", "", "Raw")
	assertProperty(t, &schema, "integer", "count", "int64", "Count")
	assertProperty(t, &schema, "string", "id", "", "ID")
	assertProperty(t, &schema, "string", "created", "date-time", "Created")
	assertProperty(t, &schema, "string", "updated", "date-time", "Updated")
	assertRef(t, &schema, "item", "Item", "#/definitions/Item")
	assertRef(t, &schema, "item_ptr", "ItemPtr", "#/definitions/Item")
	assertArrayRef(t, &schema, "items", "Items", "#/definitions/Item")
}

func TestTypeAliasesParameters(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)
	operations := make(map[string]*spec.Operation)
	require.NoError(t, (&parameterBuilder{ctx: sctx, decl: getParameter(sctx, "AliasedParams")}).Build(operations))

	op := operations["putAliased"]
	require.NotNil(t, op)
	require.Len(t, op.Parameters, 2)
	for _, param := range op.Parameters {
		switch param.Name {
		case "count":
			assert.Equal(t, "integer", param.Type)
			assert.Equal(t, "int64", param.Format)
		case "body":
			require.NotNil(t, param.Schema)
			assert.Equal(t, "#/definitions/Item", param.Schema.Ref.String())
		default:
			t.Fatalf("unexpected parameter %s", param.Name)
		}
	}
}

func TestTypeAliasesResponses(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)
	responses := make(map[string]spec.Response)
	require.NoError(t, (&responseBuilder{ctx: sctx, decl: getResponse(sctx, "AliasedResponse")}).Build(responses))

	resp, ok := responses["aliasedResponse"]
	require.True(t, ok)
	require.Contains(t, resp.Headers, "X-Count")
	assert.Equal(t, "integer", resp.Headers["X-Count"].Type)
	assert.Equal(t, "int64", resp.Headers["X-Count"].Format)
	require.NotNil(t, resp.Schema)
	assert.Equal(t, "#/definitions/Item", resp.Schema.Ref.String())
}
