package adapter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseJacocoXML_Basic(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<report name="test">
  <package name="com/example/controller">
    <sourcefile name="UserController.java">
      <line nr="10" mi="0" ci="3" mb="0" cb="0"/>
      <line nr="11" mi="2" ci="0" mb="1" cb="0"/>
      <line nr="12" mi="0" ci="1" mb="0" cb="0"/>
      <line nr="13" mi="1" ci="0" mb="0" cb="0"/>
    </sourcefile>
  </package>
</report>`

	dir := t.TempDir()
	xmlFile := filepath.Join(dir, "jacoco.xml")
	os.WriteFile(xmlFile, []byte(xmlData), 0o644)

	covered, total, err := parseJacocoXML(xmlFile, "UserController.java", 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(total) != 4 {
		t.Fatalf("expected 4 total lines, got %d", len(total))
	}
	if len(covered) != 2 {
		t.Fatalf("expected 2 covered lines, got %d", len(covered))
	}
	if !covered[10] {
		t.Fatal("expected line 10 covered")
	}
	if !covered[12] {
		t.Fatal("expected line 12 covered")
	}
	if covered[11] {
		t.Fatal("expected line 11 not covered")
	}
	if covered[13] {
		t.Fatal("expected line 13 not covered")
	}
}

func TestParseJacocoXML_LineRange(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<report name="test">
  <package name="com/example">
    <sourcefile name="Handler.java">
      <line nr="5" mi="0" ci="1" mb="0" cb="0"/>
      <line nr="10" mi="0" ci="1" mb="0" cb="0"/>
      <line nr="15" mi="0" ci="1" mb="0" cb="0"/>
      <line nr="20" mi="0" ci="1" mb="0" cb="0"/>
    </sourcefile>
  </package>
</report>`

	dir := t.TempDir()
	xmlFile := filepath.Join(dir, "jacoco.xml")
	os.WriteFile(xmlFile, []byte(xmlData), 0o644)

	covered, total, err := parseJacocoXML(xmlFile, "Handler.java", 8, 18)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(total) != 2 {
		t.Fatalf("expected 2 total lines in range, got %d", len(total))
	}
	if len(covered) != 2 {
		t.Fatalf("expected 2 covered lines in range, got %d", len(covered))
	}
	if !covered[10] {
		t.Fatal("expected line 10")
	}
	if !covered[15] {
		t.Fatal("expected line 15")
	}
}

func TestParseJacocoXML_NoMatchingFile(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<report name="test">
  <package name="com/example">
    <sourcefile name="Other.java">
      <line nr="1" mi="0" ci="1" mb="0" cb="0"/>
    </sourcefile>
  </package>
</report>`

	dir := t.TempDir()
	xmlFile := filepath.Join(dir, "jacoco.xml")
	os.WriteFile(xmlFile, []byte(xmlData), 0o644)

	covered, total, err := parseJacocoXML(xmlFile, "Handler.java", 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(total) != 0 {
		t.Fatalf("expected 0 total lines, got %d", len(total))
	}
	if len(covered) != 0 {
		t.Fatalf("expected 0 covered lines, got %d", len(covered))
	}
}

func TestParseJacocoXML_InvalidFile(t *testing.T) {
	_, _, err := parseJacocoXML("/nonexistent/jacoco.xml", "Handler.java", 0, 0)
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestParseJacocoXML_InvalidXML(t *testing.T) {
	dir := t.TempDir()
	xmlFile := filepath.Join(dir, "jacoco.xml")
	os.WriteFile(xmlFile, []byte("not xml"), 0o644)

	_, _, err := parseJacocoXML(xmlFile, "Handler.java", 0, 0)
	if err == nil {
		t.Fatal("expected error for invalid xml")
	}
}

func TestParseJacocoXML_PackagePath(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<report name="test">
  <package name="com/example/controller">
    <sourcefile name="UserController.java">
      <line nr="10" mi="0" ci="3" mb="0" cb="0"/>
    </sourcefile>
  </package>
</report>`

	dir := t.TempDir()
	xmlFile := filepath.Join(dir, "jacoco.xml")
	os.WriteFile(xmlFile, []byte(xmlData), 0o644)

	covered, total, err := parseJacocoXML(xmlFile,
		"src/main/java/com/example/controller/UserController.java", 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(total) != 1 {
		t.Fatalf("expected 1 total line, got %d", len(total))
	}
	if len(covered) != 1 {
		t.Fatalf("expected 1 covered line, got %d", len(covered))
	}
}

func TestMatchSourceFile_BaseName(t *testing.T) {
	if !matchSourceFile("Foo.java", "Foo.java", "src/main/java/com/example/Foo.java", "com/example") {
		t.Fatal("expected match by base name")
	}
}

func TestMatchSourceFile_FullPath(t *testing.T) {
	if !matchSourceFile("Foo.java", "Foo.java", "com/example/Foo.java", "com/example") {
		t.Fatal("expected match by full path")
	}
}

func TestMatchSourceFile_NoMatch(t *testing.T) {
	if matchSourceFile("Bar.java", "Foo.java", "com/example/Foo.java", "com/other") {
		t.Fatal("expected no match")
	}
}

// fakeJavaEnv points HOME at an empty dir (so findJacocoCLI falls back) and puts
// a fake `java` script first on PATH. It chdirs into a fresh work dir and returns
// a jacoco dir that already holds a jacoco.exec file.
func fakeJavaEnv(t *testing.T, script string) string {
	t.Helper()
	work := t.TempDir()
	orig, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(orig) })
	os.Chdir(work)
	t.Setenv("HOME", t.TempDir())

	binDir := filepath.Join(work, "bin")
	os.MkdirAll(binDir, 0o755)
	os.WriteFile(filepath.Join(binDir, "java"), []byte("#!/bin/bash\n"+script), 0o755)
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))

	jdir := filepath.Join(work, "jacoco")
	os.MkdirAll(jdir, 0o755)
	os.WriteFile(filepath.Join(jdir, "jacoco.exec"), []byte("exec"), 0o644)
	return jdir
}

func TestJavaCollect_ReportCommandError(t *testing.T) {
	a := &JavaAdapter{jacocoDir: fakeJavaEnv(t, "echo boom >&2\nexit 1\n")}
	if _, err := a.Collect("Handler.java", 1, 5); err == nil {
		t.Fatal("expected jacococli report error")
	}
}

func TestJavaCollect_ParseError(t *testing.T) {
	// The report command "succeeds" but writes no XML → parse error.
	a := &JavaAdapter{jacocoDir: fakeJavaEnv(t, "exit 0\n")}
	if _, err := a.Collect("Handler.java", 1, 5); err == nil {
		t.Fatal("expected parse jacoco xml error")
	}
}

func TestJavaCollect_Success(t *testing.T) {
	// The fake jacococli writes a report to the path following --xml.
	script := `while [ $# -gt 0 ]; do
  if [ "$1" = "--xml" ]; then out="$2"; fi
  shift
done
cat > "$out" <<'XML'
<report name="t">
  <package name="com/example">
    <sourcefile name="Handler.java">
      <line nr="2" mi="0" ci="3" mb="0" cb="0"/>
      <line nr="3" mi="2" ci="0" mb="0" cb="0"/>
    </sourcefile>
  </package>
</report>
XML
`
	a := &JavaAdapter{jacocoDir: fakeJavaEnv(t, script)}
	handler := filepath.Join("src", "main", "java", "com", "example", "Handler.java")
	os.MkdirAll(filepath.Dir(handler), 0o755)
	os.WriteFile(handler, []byte("class H {\n  void ok() {}\n  void miss() {}\n}\n"), 0o644)

	cov, err := a.Collect(handler, 1, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cov.Total != 2 || cov.Covered != 1 || cov.Percent != 50 {
		t.Fatalf("unexpected coverage: %+v", cov)
	}
	if len(cov.Uncovered) != 1 || cov.Uncovered[0].Line != 3 {
		t.Fatalf("expected line 3 uncovered, got %+v", cov.Uncovered)
	}

	// Same report but the handler source is unreadable → Uncovered is nil.
	cov, err = a.Collect(filepath.Join("missing", "com", "example", "Handler.java"), 1, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cov.Total != 2 || cov.Uncovered != nil {
		t.Fatalf("expected totals with nil Uncovered, got %+v", cov)
	}
}

func TestJavaCollect_AbsDirError(t *testing.T) {
	tmpDir := t.TempDir()
	orig, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(orig) })
	os.Chdir(tmpDir)
	os.RemoveAll(tmpDir)

	a := &JavaAdapter{jacocoDir: "relative/jacoco"}
	if _, err := a.Collect("Handler.java", 1, 5); err == nil {
		t.Fatal("expected abs jacoco dir error")
	}
}

func TestFindJacocoCLI_MavenRepo(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".m2", "repository", "org", "jacoco", "org.jacoco.cli", "0.8.11")
	os.MkdirAll(dir, 0o755)
	jar := filepath.Join(dir, "org.jacoco.cli-0.8.11-nodeps.jar")
	os.WriteFile(jar, []byte("x"), 0o644)
	if got := findJacocoCLI(); got != jar {
		t.Fatalf("expected %s, got %s", jar, got)
	}
}
