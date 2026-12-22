package e2e_test

import (
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var (
	docopsBinary string
	repoRoot     = filepath.Join("..", "..")
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "docops-e2e-")
	if err != nil {
		panic(err)
	}
	docopsBinary = filepath.Join(dir, "docops")
	if runtime.GOOS == "windows" {
		docopsBinary += ".exe"
	}

	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	build := exec.Command(goBin, "build", "-o", docopsBinary, "./cmd/docops")
	build.Dir = repoRoot
	if output, err := build.CombinedOutput(); err != nil {
		panic("building docops: " + err.Error() + "\n" + string(output))
	}

	code := m.Run()
	if err := os.RemoveAll(dir); err != nil {
		panic(err)
	}
	os.Exit(code)
}

func TestHelloUsesDefaultName(t *testing.T) {
	output, err := exec.Command(docopsBinary).CombinedOutput()
	if err != nil {
		t.Fatalf("running docops: %v\n%s", err, output)
	}

	if got, want := strings.TrimSpace(string(output)), "Hello World!"; got != want {
		t.Errorf("greeting = %q, want %q", got, want)
	}
}

func TestDebugFlagIsOverviewAlias(t *testing.T) {
	cmd := exec.Command(docopsBinary, "-debug")
	cmd.Dir = filepath.Join(repoRoot, "examples", "hello-world")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("running docops -debug: %v\n%s", err, output)
	}

	got := string(output)
	for _, want := range []string{
		"catalog:",
		"count: 5",
		"AsyncAPI: Hello World Events",
		"OpenAPI: Hello World API",
		"C4: Hello World System",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("debug output = %q, want %q", got, want)
		}
	}
	for _, reject := range []string{"kind: AsyncAPI", "source:", "structure:"} {
		if strings.Contains(got, reject) {
			t.Errorf("debug output = %q, want no %q", got, reject)
		}
	}
}

func TestDebugDepthFlags(t *testing.T) {
	for _, test := range []struct {
		flag    string
		want    []string
		rejects []string
	}{
		{
			flag:    "-d",
			want:    []string{"catalog:", "count: 5", "AsyncAPI: Hello World Events", "OpenAPI: Hello World API", "C4: Hello World System"},
			rejects: []string{"source:", "structure:"},
		},
		{
			flag:    "-dd",
			want:    []string{"catalog:", "count: 5", `source: "`, "kind: AsyncAPI", "kind: C4", `description: "`},
			rejects: []string{"structure:"},
		},
		{
			flag: "-ddd",
			want: []string{"catalog:", "structure:", "channels:", "methods:", `GET /hello`, "properties:", "fields:", "elements:", "relationships:", "Hello World System"},
		},
	} {
		t.Run(test.flag, func(t *testing.T) {
			cmd := exec.Command(docopsBinary, test.flag)
			cmd.Dir = filepath.Join(repoRoot, "examples", "hello-world")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("running docops %s: %v\n%s", test.flag, err, output)
			}
			got := string(output)
			for _, want := range test.want {
				if !strings.Contains(got, want) {
					t.Errorf("debug output = %q, want %q", got, want)
				}
			}
			for _, reject := range test.rejects {
				if strings.Contains(got, reject) {
					t.Errorf("debug output = %q, want no %q", got, reject)
				}
			}
		})
	}
}

func TestHelpListsCanonicalFlags(t *testing.T) {
	cmd := exec.Command(docopsBinary, "-h")
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("running docops -h: %v\n%s", err, output)
	}

	got := string(output)
	for _, want := range []string{"-html", "-md", "-txt", "-pdf", "-web", "-tui"} {
		if !strings.Contains(got, want) {
			t.Errorf("help output = %q, want %q", got, want)
		}
	}
	for _, removed := range []string{"  -p\n", "-serve", "-server", "-d", "-dd", "-ddd", "-debug"} {
		if strings.Contains(got, removed) {
			t.Errorf("help output = %q, want no %q", got, removed)
		}
	}
}

func TestTXTFlagOutput(t *testing.T) {
	cmd := exec.Command(docopsBinary, "-txt")
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("running docops -txt: %v\n%s", err, output)
	}

	got := string(output)
	for _, want := range []string{
		"Hello World!",
		"Specifications:",
		"- AsyncAPI: Hello World Events",
		"- Avro: Greeting",
		"- C4: Hello World System",
		"- JSON Schema: Hello World Schema",
		"- OpenAPI: Hello World API",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("static plain text = %q, want %q", got, want)
		}
	}
}

func TestTUIModeRendersMessage(t *testing.T) {
	cmd := exec.Command(docopsBinary, "-tui")
	cmd.Dir = repoRoot
	cmd.Stdin = strings.NewReader("q\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("running docops -tui: %v\n%s", err, output)
	}

	got := string(output)
	for _, want := range []string{
		"Hello World!",
		"Specifications:",
		"AsyncAPI: Hello World Events",
		"Avro: Greeting",
		"C4: Hello World System",
		"JSON Schema: Hello World Schema",
		"OpenAPI: Hello World API",
		"q: quit",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("TUI output = %q, want %q", got, want)
		}
	}
	if strings.Contains(got, "<html") {
		t.Errorf("TUI output = %q, want no HTML", got)
	}
}

func TestHTMLFlagOutput(t *testing.T) {
	cmd := exec.Command(docopsBinary, "-html")
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("running docops -html: %v\n%s", err, output)
	}

	got := string(output)
	for _, want := range []string{
		"<!doctype html>",
		"<h1>Hello World!</h1>",
		"<h2>Specifications</h2>",
		"<li><strong>AsyncAPI</strong>: Hello World Events</li>",
		"<li><strong>Avro</strong>: Greeting</li>",
		"<li><strong>C4</strong>: Hello World System</li>",
		"<li><strong>JSON Schema</strong>: Hello World Schema</li>",
		"<li><strong>OpenAPI</strong>: Hello World API</li>",
		"<style>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("static HTML = %q, want %q", got, want)
		}
	}
}

func TestMDFlagOutput(t *testing.T) {
	cmd := exec.Command(docopsBinary, "-md")
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("running docops -md: %v\n%s", err, output)
	}

	got := string(output)
	for _, want := range []string{
		"# Hello World!",
		"## Specifications",
		"- AsyncAPI: Hello World Events",
		"- Avro: Greeting",
		"- C4: Hello World System",
		"- JSON Schema: Hello World Schema",
		"- OpenAPI: Hello World API",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("static Markdown = %q, want %q", got, want)
		}
	}
	if strings.Contains(got, "<html") {
		t.Errorf("static Markdown = %q, want no HTML", got)
	}
}

func TestPDFFlagsOutput(t *testing.T) {
	for _, flag := range []string{"-pdf"} {
		t.Run(flag, func(t *testing.T) {
			cmd := exec.Command(docopsBinary, flag)
			cmd.Dir = repoRoot
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("running docops %s: %v\n%s", flag, err, output)
			}

			got := string(output)
			if !strings.HasPrefix(got, "%PDF-1.4\n") {
				t.Errorf("PDF output = %q, want PDF header", got)
			}
			for _, want := range []string{
				"/Type /Catalog",
				"(Hello World!) Tj",
				"(AsyncAPI: Hello World Events) Tj",
				"(Avro: Greeting) Tj",
				"(C4: Hello World System) Tj",
				"(JSON Schema: Hello World Schema) Tj",
				"(OpenAPI: Hello World API) Tj",
				"%%EOF\n",
			} {
				if !strings.Contains(got, want) {
					t.Errorf("PDF output missing %q", want)
				}
			}
		})
	}
}

func TestServerModeServesHelloWorld(t *testing.T) {
	addr := freeAddr(t)
	cmd := exec.Command(docopsBinary, "--web="+addr)
	cmd.Dir = repoRoot
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting docops server: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	url := "http://" + addr + "/hello"
	var (
		resp *http.Response
		err  error
	)
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err = http.Get(url)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("server at %s never became ready: %v", addr, err)
		}
		time.Sleep(25 * time.Millisecond)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading response: %v", err)
	}
	if got, want := resp.Header.Get("Content-Type"), "text/html; charset=utf-8"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	got := string(body)
	if !strings.Contains(got, "<!doctype html>") ||
		!strings.Contains(got, "<h1>Hello World!</h1>") ||
		!strings.Contains(got, "<h2>Specifications</h2>") ||
		!strings.Contains(got, "<li><strong>AsyncAPI</strong>: Hello World Events</li>") ||
		!strings.Contains(got, "<li><strong>Avro</strong>: Greeting</li>") ||
		!strings.Contains(got, "<li><strong>C4</strong>: Hello World System</li>") ||
		!strings.Contains(got, "<li><strong>JSON Schema</strong>: Hello World Schema</li>") ||
		!strings.Contains(got, "<li><strong>OpenAPI</strong>: Hello World API</li>") {
		t.Errorf("response body = %q, want semantic HTML with greeting and specifications", got)
	}
	if !strings.Contains(got, "<style>") || !strings.Contains(got, ":not(pre)>code") {
		t.Errorf("response body = %q, want inlined CSS", got)
	}
	if strings.Contains(got, `<link rel="stylesheet"`) {
		t.Errorf("response body = %q, want no external stylesheet", got)
	}
}

func TestRoadmapStructurizrDSLExample(t *testing.T) {
	dir := filepath.Join(repoRoot, "examples", "roadmap", "01-inventory")
	run := func(flag string) string {
		t.Helper()
		cmd := exec.Command(docopsBinary, flag)
		cmd.Dir = dir
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("running docops %s: %v\n%s", flag, err, output)
		}
		return string(output)
	}

	debug := run("-ddd")
	for _, want := range []string{
		"kind: C4",
		`id: "docops:c4://examples/roadmap/01-inventory/logistics.dsl"`,
		`title: "Logistics Platform"`,
		`"container:Order Entry API [OpenAPI 3.1]"`,
		`"customer -> order-entry-api: Places orders (HTTPS/JSON)"`,
		"model:",
		`views: ["SystemContext [systemContext] scope=\"logistics-platform\" \"System context for the logistics platform.\""`,
		`kind="container" id="order-entry-api" name="Order Entry API"`,
		`technology="OpenAPI 3.1"`,
	} {
		if !strings.Contains(debug, want) {
			t.Errorf("debug output = %q, want %q", debug, want)
		}
	}

	plain := run("-txt")
	for _, want := range []string{
		"Architecture inventory:",
		"Views: SystemContext (systemContext): System context for the logistics platform., Containers (container): Containers of the logistics platform.",
		"People:\n- Customer: Places orders and asks about order status.",
		"Software systems:\n- Logistics Platform: Accepts and tracks customer orders.",
		"Containers:\n- Order Entry API [OpenAPI 3.1]: Accepts new orders and exposes order status.",
		"Relationships:\n- Customer -> Order Entry API: Places orders (HTTPS/JSON)",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("plain text = %q, want %q", plain, want)
		}
	}

	html := run("-html")
	for _, want := range []string{
		"<h2>Architecture inventory</h2>",
		"<h3>Logistics Platform</h3>",
		"<h4>People</h4>",
		"<li>Customer: Places orders and asks about order status.</li>",
		"<h4>Containers</h4>",
		"<li>Order Entry API [OpenAPI 3.1]: Accepts new orders and exposes order status.</li>",
		"<li>Customer -&gt; Order Entry API: Places orders (HTTPS/JSON)</li>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML = %q, want %q", html, want)
		}
	}

	markdown := run("-md")
	for _, want := range []string{
		"## Architecture inventory",
		"### Logistics Platform",
		"- SystemContext (systemContext): System context for the logistics platform.",
		"- Order Entry API \\[OpenAPI 3.1\\]: Accepts new orders and exposes order status.",
		"- Customer -\\> Order Entry API: Places orders (HTTPS/JSON)",
	} {
		if !strings.Contains(markdown, want) {
			t.Errorf("Markdown = %q, want %q", markdown, want)
		}
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("finding a free port: %v", err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("releasing free port: %v", err)
	}
	return addr
}
