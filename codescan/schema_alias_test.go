package codescan

import (
	"encoding/json"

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

func buildAliasModelJSON(t *testing.T, sctx *scanCtx, name string) string {
	decl, ok := sctx.FindDecl(typeAliasesPkg, name)
	require.True(t, ok, "declaration %s not found", name)

	models := make(map[string]spec.Schema)
	require.NoError(t, (&schemaBuilder{ctx: sctx, decl: decl}).Build(models))

	b, err := json.Marshal(models)
	require.NoError(t, err)
	return string(b)
}

func TestTypeAliasesAnnotatedAlias(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)

	indexed := false
	for ident := range sctx.app.Models {
		if ident.Name == "CustomerAlias" {
			indexed = true
		}
	}
	assert.True(t, indexed, "annotated alias CustomerAlias is not indexed as a model")

	assert.JSONEq(t, `{"customerAlias":{"type":"object","properties":{"name":{"type":"string","x-go-name":"Name"}},
		"x-go-name":"CustomerAlias","x-go-package":"`+typeAliasesPkg+`"}}`, buildAliasModelJSON(t, sctx, "CustomerAlias"))
}

func TestTypeAliasesAllOf(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)
	assert.JSONEq(t, `{"allOfAliased":{"allOf":[
		{"type":"object","properties":{"id":{"type":"string","x-go-name":"ID"}}},
		{"type":"object","properties":{"extra":{"type":"string","x-go-name":"Extra"}}}],
		"x-go-name":"AllOfAliased","x-go-package":"`+typeAliasesPkg+`"}}`, buildAliasModelJSON(t, sctx, "AllOfAliased"))
}

func TestTypeAliasesEmbeddedInterface(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)
	assert.JSONEq(t, `{"thing":{"type":"object","allOf":[
		{"type":"object","properties":{"GetName":{"type":"string"}}},
		{"type":"object","allOf":[{"type":"object","properties":{"GetName":{"type":"string"}}}],"properties":{"GetID":{"type":"string"}}}],
		"properties":{"GetID":{"type":"string"}},"x-go-name":"Thing","x-go-package":"`+typeAliasesPkg+`"}}`, buildAliasModelJSON(t, sctx, "Thing"))
}

func TestTypeAliasesEmbeddedParameters(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)
	operations := make(map[string]*spec.Operation)
	require.NoError(t, (&parameterBuilder{ctx: sctx, decl: getParameter(sctx, "EmbeddedAliasParams")}).Build(operations))

	op := operations["listAliased"]
	require.NotNil(t, op)
	names := make([]string, 0, len(op.Parameters))
	for _, param := range op.Parameters {
		assert.Equal(t, "query", param.In)
		names = append(names, param.Name)
	}
	assert.ElementsMatch(t, []string{"limit", "name"}, names)
}

func TestTypeAliasesEmbeddedResponse(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)
	responses := make(map[string]spec.Response)
	require.NoError(t, (&responseBuilder{ctx: sctx, decl: getResponse(sctx, "EmbeddedAliasResponse")}).Build(responses))

	resp, ok := responses["embeddedAliasResponse"]
	require.True(t, ok)
	require.Contains(t, resp.Headers, "X-Rate")
	assert.Equal(t, "integer", resp.Headers["X-Rate"].Type)
	assert.Equal(t, "int64", resp.Headers["X-Rate"].Format)
}

func TestTypeAliasesDeclForType(t *testing.T) {
	sctx := loadTypeAliasesPkgsCtx(t)
	pkg, ok := sctx.PkgForPath(typeAliasesPkg)
	require.True(t, ok)

	alias := pkg.Types.Scope().Lookup("ItemAlias")
	require.NotNil(t, alias)

	decl, found := sctx.DeclForType(alias.Type())
	require.True(t, found)
	assert.Equal(t, "Item", decl.Ident.Name)
}
