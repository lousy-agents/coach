package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
)

// routeHandlerPackages are the packages whose HandlerFunc type is a route handler's signature: net/http's
// func(http.ResponseWriter, *http.Request), gin's func(*gin.Context) and echo's func(echo.Context) error. A package is
// matched by its import path, so a project's own type with the same name is not a route handler.
var routeHandlerPackages = []string{"net/http", "github.com/gin-gonic/gin", "github.com/labstack/echo/v4"}

// routeHandlerSignatures are the HandlerFunc signatures of the route-handler packages in this root's build.
func routeHandlerSignatures(prog *ssa.Program, pkgs []*packages.Package) []types.Type {
	var signatures []types.Type
	for _, path := range routeHandlerPackages {
		if sig := handlerFuncSignature(prog, pkgs, path); sig != nil {
			signatures = append(signatures, sig)
		}
	}
	return signatures
}

// handlerFuncSignature looks up pkgPath's HandlerFunc underlying signature from prog or the initial packages'
// type-checker import graph, returning nil if the package was not part of this root's build or its HandlerFunc is not a
// function type.
func handlerFuncSignature(prog *ssa.Program, pkgs []*packages.Package, pkgPath string) types.Type {
	tp := typesPackageByPath(prog, pkgs, pkgPath)
	if tp == nil {
		return nil
	}
	obj := tp.Scope().Lookup("HandlerFunc")
	if obj == nil {
		return nil
	}
	if _, ok := obj.Type().Underlying().(*types.Signature); !ok {
		return nil
	}
	return obj.Type().Underlying()
}

func hasRouteHandlerSignature(sig *types.Signature, handlerSigs []types.Type) bool {
	for _, handlerSig := range handlerSigs {
		if types.Identical(sig, handlerSig) {
			return true
		}
	}
	return false
}
