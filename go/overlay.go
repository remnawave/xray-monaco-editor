//go:build ignore

// Generate a Go build overlay for config validation without proxy runtimes.
package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const root = "assets/xray-patched"
const inet = "transport/internet/"

// Keep the protobuf schemas and the helpers called by infra/conf.
// An empty list keeps the whole file. For mixed files select declarations
// from the pinned upstream sources so defaults and checks stay in sync.
var keep = map[string][]string{
	"core/core.go":                                 {},
	"proxy/tun/wfp_leak.go":                        {},
	"proxy/vless/vless.go":                         {"XRV"},
	"proxy/shadowsocks_2022/cipher.go":             {},
	"proxy/shadowsocks_2022/shadowsocks_2022.go":   {"MethodAES128GCM", "MethodAES256GCM", "MethodChaCha20Poly1305"},
	inet + "config.go":                             {},
	inet + "stat/connection.go":                    {},
	inet + "finalmask/xdns/domain.go":              {},
	inet + "finalmask/xmc/derivation.go":           {},
	inet + "hysteria/congestion/bbr/bbr_sender.go": {"Profile", "ProfileStandard", "ProfileConservative", "ProfileAggressive"},
	inet + "kcp/config.go":                         {},
	inet + "kcp/kcp.go":                            {},
	inet + "masque/config.go":                      {"DefaultPath"},
	inet + "masque/warp.go":                        {"WarpHost", "WarpPath"},
	inet + "splithttp/common.go":                   {},
	inet + "splithttp/config.go":                   {"PredefinedTable"},
	inet + "tls/tls.go":                            {"init", "GetFingerprint", "PresetFingerprints", "ModernFingerprints", "OtherFingerprints"},
	inet + "xdrive/s3.go":                          {"ValidateS3Config", "validS3Name"},
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func subset(path string, keepDecl ast.Filter) string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	check(err)
	ast.FilterFile(file, keepDecl)
	used := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
		}
		return true
	})
	var buf bytes.Buffer
	buf.WriteString("package " + file.Name.Name + "\n")
	for _, imp := range file.Imports {
		name := filepath.Base(strings.Trim(imp.Path.Value, "\""))
		if name == "v2" { // github.com/klauspost/cpuid/v2
			name = "cpuid"
		}
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if used[name] {
			buf.WriteString("import ")
			check(format.Node(&buf, fset, imp))
			buf.WriteByte('\n')
		}
	}
	for _, decl := range file.Decls {
		check(format.Node(&buf, fset, decl))
		buf.WriteByte('\n')
	}
	dest := filepath.Join("assets/validator", strings.TrimPrefix(path, root+"/"))
	check(os.MkdirAll(filepath.Dir(dest), 0755))
	check(os.WriteFile(dest, buf.Bytes(), 0644))
	return dest
}

func main() {
	browser := root + "/common/utils/browser.go"
	// Keep the default user agent strings without pulling in net/http.
	replace := map[string]string{browser: subset(browser, func(name string) bool {
		return name != "applyMasqueradedHeaders" && name != "TryDefaultHeadersWith"
	})}
	for _, dir := range []string{"app", "core", "proxy", "transport/internet"} {
		check(filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || (strings.HasSuffix(path, ".pb.go") && !strings.HasSuffix(path, "_grpc.pb.go")) {
				return nil
			}
			names, ok := keep[strings.TrimPrefix(path, root+"/")]
			if !ok {
				replace[path] = ""
			} else if len(names) > 0 {
				replace[path] = subset(path, func(name string) bool { return slices.Contains(names, name) })
			}
			return nil
		}))
	}
	check(json.NewEncoder(os.Stdout).Encode(map[string]any{"Replace": replace}))
}
