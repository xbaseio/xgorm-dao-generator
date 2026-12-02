package main

import (
	"go/token"
	"go/types"
	"testing"
)

func TestModelNamesWithDigits(t *testing.T) {
	for _, name := range []string{"OptionPropV2", "OptionPropV12", "Option2PropV3"} {
		m := newModel(&options{fileNameStyle: pascalCase})
		m.setModelName(name)
		if m.modelClassName != name || m.daoClassName != name || m.daoPrefixName != name {
			t.Errorf("%s: got model %q, DAO %q, prefix %q", name, m.modelClassName, m.daoClassName, m.daoPrefixName)
		}
		if want := "o" + name[1:]; m.daoVariableName != want || m.modelVariableName != want {
			t.Errorf("%s: got DAO variable %q and model variable %q, want %q", name, m.daoVariableName, m.modelVariableName, want)
		}
		if m.daoOutputFile != name+".go" {
			t.Errorf("%s: got filename %q", name, m.daoOutputFile)
		}
	}

	m := newModel(&options{subPkgEnable: true, subPkgStyle: lowerCase})
	m.setModelName("OptionPropV2")
	m.setDaoPkgPath("example.com/dao")
	if m.daoPkgName != "optionpropv2" || m.daoPkgPath != "example.com/dao/optionpropv2" {
		t.Errorf("got DAO package %q at %q", m.daoPkgName, m.daoPkgPath)
	}
}

func TestParseEmbeddedFields(t *testing.T) {
	inner := types.NewStruct([]*types.Var{
		types.NewField(token.NoPos, nil, "CreatedAt", types.Typ[types.String], false),
		types.NewField(token.NoPos, nil, "Ignored", types.Typ[types.String], false),
	}, []string{
		`gorm:"column:created_at"`,
		`gorm:"-"`,
	})
	named := types.NewNamed(types.NewTypeName(token.NoPos, nil, "ModelTime", nil), inner, nil)

	fields := parseEmbeddedFields(named)
	if len(fields) != 1 {
		t.Fatalf("expected one persisted field, got %d", len(fields))
	}
	if fields[0].name != "CreatedAt" || fields[0].column != "created_at" {
		t.Fatalf("unexpected field: %#v", fields[0])
	}
}
