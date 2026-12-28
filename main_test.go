package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	urlpkg "net/url"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/powerman/check"
	"github.com/powerman/gotest/testexec"
)

func TestFlagHelp(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	out, err := testexec.Func(t, main, "-h").CombinedOutput()
	t.Nil(err)
	t.Match(out, "Usage:")
}

func TestGetVersionFromBuildInfo(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	// Test with nil buildInfo
	version := getVersionFromBuildInfo(nil)
	t.Equal(version, versionUnknown)

	// Table-driven tests for different version scenarios
	tests := []struct {
		name     string
		version  string
		expected string
	}{
		{
			name:     "empty version",
			version:  "",
			expected: versionUnknown,
		},
		{
			name:     "devel version",
			version:  "(devel)",
			expected: versionUnknown,
		},
		{
			name:     "valid version",
			version:  "v1.2.3",
			expected: "v1.2.3",
		},
		{
			name:     "version without v prefix",
			version:  "1.2.3",
			expected: "1.2.3",
		},
	}

	for _, tc := range tests {
		tt.Run(tc.name, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			buildInfo := &debug.BuildInfo{
				Main: debug.Module{Version: tc.version},
			}
			result := getVersionFromBuildInfo(buildInfo)
			t.Equal(result, tc.expected)
		})
	}
}

func TestFlagVersion(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	out, err := testexec.Func(t, main, "-version").CombinedOutput()
	t.Nil(err)
	t.Match(out, getVersion())
}

func TestFlag(t *testing.T) {
	t.Parallel()

	cases := []struct {
		flags []string
		want  string
	}{
		{[]string{"-env", "file:///dev/null"}, `http/https`},
		{[]string{"-env", "/dev/null"}, ``},
		{[]string{"-env", "http://file.ini"}, ``},
		{[]string{"-env", "https://file.ini"}, ``},
		{[]string{"-env-header", ""}, `name:value`},
		{[]string{"-env-header", "bad"}, `name:value`},
		{[]string{"-env-header", " : "}, `name:value`},
		{[]string{"-env-header", " name : "}, `name:value`},
		{[]string{"-env-header", " : value "}, `name:value`},
		{[]string{"-env-header", "n:v", "-env-header", ":", "-env-header", "n:v"}, `name:value`},
		{[]string{"-env-header", " name : some value "}, `-env with HTTP`},
		{[]string{"-env-header", "n:v", "-env", "/dev/null"}, `-env with HTTP`},
		{[]string{"-template", ""}, `src:dst or src`},
		{[]string{"-template", "aa:bb:cc"}, `src:dst or src`},
		{[]string{"-template", ":"}, `src:dst or src`},
		{[]string{"-template", ":b"}, `src:dst or src`},
		{[]string{"-template", " "}, ``},
		{[]string{"-template", "a", "-template", "a:", "-template", "a:b"}, ``},
		{[]string{"-no-overwrite"}, `-template`},
		{[]string{"-no-overwrite", "-template", "a"}, ``},
		{[]string{"-template-strict"}, `-template`},
		{[]string{"-template-strict", "-template", "a"}, ``},
		{[]string{"-delims", ""}, `left:right`},
		{[]string{"-delims", ":"}, `left:right`},
		{[]string{"-delims", "a:"}, `left:right`},
		{[]string{"-delims", ":b"}, `left:right`},
		{[]string{"-delims", "a a:b"}, `left:right`},
		{[]string{"-delims", "a:b"}, `-template`},
		{[]string{"-delims", " a: b ", "-template", "a"}, ``},
		{[]string{"-wait", ""}, `file/tcp/tcp4/tcp6/unix/http/https/amqp/amqps`},
		{[]string{"-wait", "/dev/null"}, `file/tcp/tcp4/tcp6/unix/http/https/amqp/amqps`},
		{[]string{"-wait", "file:///dev/null", "-wait", "http:", "-wait", "https:"}, ``},
		{[]string{"-wait", "tcp:", "-wait", "tcp4:", "-wait", "tcp6:", "-wait", "unix:"}, ``},
		{[]string{"-wait", "postgres:", "-wait", "postgresql:"}, ``},
		{[]string{"-wait-list", "tcp: tcp4: http: https: unix: file:"}, ``},
		{[]string{"-wait-http-header", ""}, `name:value`},
		{[]string{"-wait-http-header", "a:b"}, `-wait with HTTP`},
		{[]string{"-wait-http-header", "a:b", "-wait", "unix:"}, `-wait with HTTP`},
		{[]string{"-wait-http-header", "a:b", "-wait", "http:"}, ``},
		{[]string{"-wait-http-header", "a:b", "-wait", "https:"}, ``},
		{[]string{"-skip-tls-verify"}, `-wait/-env`},
		{[]string{"-skip-tls-verify", "-wait", "unix:"}, `-wait/-env`},
		{[]string{"-skip-tls-verify", "-wait", "postgres:"}, `-wait/-env`},
		{[]string{"-skip-tls-verify", "-env", "http:"}, ``},
		{[]string{"-skip-tls-verify", "-wait", "http:"}, ``},
		{[]string{"-cacert", "/dev/null"}, `-wait/-env`},
		{[]string{"-cacert", "/dev/null", "-wait", "unix:"}, `-wait/-env`},
		{[]string{"-cacert", "/dev/null", "-env", "http:"}, ``},
		{[]string{"-cacert", "/dev/null", "-wait", "http:"}, ``},
		{[]string{"-cacert", "/dev/null", "-wait", "postgres:"}, ``},
		{[]string{"-cacert", "/dev/null", "-wait", "postgresql:"}, ``},
		{[]string{"-wait-http-skip-redirect"}, `-wait with HTTP`},
		{[]string{"-wait-http-skip-redirect", "-wait", "unix:"}, `-wait with HTTP`},
		{[]string{"-wait-http-skip-redirect", "-wait", "http:"}, ``},
		{[]string{"-wait-http-status-code", ""}, `syntax`},
		{[]string{"-wait-http-status-code", "99"}, `between 100 and 599`},
		{[]string{"-wait-http-status-code", "600"}, `between 100 and 599`},
		{[]string{"-wait-http-status-code", "200"}, `-wait with HTTP`},
		{[]string{"-wait-http-status-code", "200", "-wait-http-status-code", "201", "-wait", "http:"}, ``},
		{[]string{"-timeout", "1s"}, ``},
		{[]string{"-wait-retry-interval", "1s"}, ``},
		{[]string{"-stdout", "", "-stdout", " ", "-stderr", "  "}, ``},
		{[]string{"-exec"}, `require command to exec`},
		{[]string{"-exec", "-stdout", "/dev/null"}, `not supported`},
		{[]string{"-exec", "-stderr", "/dev/null"}, `not supported`},
	}
	for _, v := range cases {
		t.Run(strings.Join(v.flags, " "), func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			// Skip tests with invalid Windows filenames because they return
			// different error messages than Unix-like systems not handled
			// by os.IsNotExist() used in flag.go.
			if isWindows {
				for _, flag := range v.flags {
					if flag == ":" || flag == " : " || flag == " name : " || flag == " : value " {
						t.Skip("Skipping test with Windows-incompatible filename")
					}
				}
			}
			flags := append(v.flags, "-version") //nolint:gocritic // By design.
			out, err := testexec.Func(t, main, flags...).CombinedOutput()
			if v.want == "" {
				t.Nil(err)
				t.Match(out, getVersion())
			} else {
				t.Match(err, "exit status 2")
				t.Match(out, `invalid value .* `+v.flags[0]+`:.*`+v.want)
			}
		})
	}
}

func TestFailedINI(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	out, err := testexec.Func(t, main, "-exit-code", "42", "-env", "nosuch.ini").CombinedOutput()
	t.Match(err, "exit status 42")
	t.Match(out, `nosuch.ini:.*(no such file|cannot find the file)`)
}

func TestFailedTemplate(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	out, err := testexec.Func(t, main, "-template", "nosuch.tmpl").CombinedOutput()
	t.Match(err, "exit status 123")
	t.Match(out, `nosuch.tmpl:.*(no such file|cannot find the file)`)
}

func TestFailedStrictTemplate(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	out, err := testexec.Func(t, main, "-template", "testdata/src1.tmpl", "-template-strict").CombinedOutput()
	t.Match(err, "exit status 123")
	t.Match(out, `no entry for key "C"`)
}

func TestFailedWait(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)
	badPath := `/nosuch`
	if isWindows {
		badPath = `C:\nosuch`
	}
	out, err := testexec.Func(t, main, "-wait", t.FileURI(badPath), "-timeout", "0.1s").CombinedOutput()
	t.Match(err, "exit status 123")
	t.Match(out, `/nosuch:.*(no such file|cannot find the file)`)
}

func TestNothing(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	out, err := testexec.Func(t, main).CombinedOutput()
	t.Nil(err)
	t.Match(out, `^$`)
}

func TestTail(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	var logf [4]*os.File
	var logn [4]string
	if os.Getenv("GO_WANT_HELPER_PROCESS") == "" { // don't do this again in subprocess
		for i := range logf {
			logf[i] = t.NoErrFile(os.CreateTemp(t.TempDir(), "gotest"))
			logn[i] = logf[i].Name()
			defer os.Remove(logn[i]) //nolint:gocritic,revive,nolintlint // By design.
			defer logf[i].Close()    //nolint:gocritic,revive,nolintlint // By design.
		}
	}

	cmd := testexec.Func(t, main,
		"-stdout", logn[0], "-stdout", logn[1],
		"-stderr", logn[2], "-stderr", logn[3],
	)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	t.Nil(cmd.Start())

	time.Sleep(testSecond)
	for i := range logf {
		t.NoErr(fmt.Fprintf(logf[i], "log%d\n", i))
	}
	time.Sleep(testSecond)

	t.Nil(cmd.Process.Kill())
	if isWindows {
		cmd.Wait() // No SIGKILL on Windows.
	} else {
		t.Match(cmd.Wait(), `signal: killed`)
	}
	stdout := cmd.Stdout.(*bytes.Buffer).String()
	stderr := cmd.Stderr.(*bytes.Buffer).String()
	t.Match(stdout, `(?m)^log0$`)
	t.Match(stdout, `(?m)^log1$`)
	t.Match(stderr, `(?m)^log2$`)
	t.Match(stderr, `(?m)^log3$`)
}

func TestWaitList(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	var logn, filen, fileURI, unixn string
	if os.Getenv("GO_WANT_HELPER_PROCESS") == "" { // don't do this again in subprocess
		logf := t.NoErrFile(os.CreateTemp(t.TempDir(), "gotest"))
		logn = logf.Name()
		defer os.Remove(logn)
		defer logf.Close()
		filen = t.TempPath()
		fileURI = t.FileURI(filen)
		unixn = t.TempPath()
	}

	lnTCP := t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0"))
	t.Nil(lnTCP.Close())
	lnTCP4 := t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0"))
	t.Nil(lnTCP4.Close())
	mux := http.NewServeMux()
	ts := httptest.NewUnstartedServer(mux)
	t.Cleanup(ts.Close)

	waitListStr := "tcp://" + lnTCP.Addr().String() + " tcp4://" + lnTCP4.Addr().String()
	if !isWindows {
		waitListStr += " unix://" + unixn
	}
	args := []string{ //nolint:prealloc // False positive.
		"-env", "testdata/env1.ini",
		"-template", "testdata/src1.tmpl",
		"-no-overwrite",
		"-wait", fileURI,
		"-wait-list", waitListStr,
		"-wait", "http://" + ts.Listener.Addr().String() + "/redirect",
		"-timeout", testSecond.String(),
		"-wait-retry-interval", (testSecond / 10).String(),
		"-stderr", logn,
	}
	args = append(args, shellCmd...)
	cmd := testexec.Func(t, main, args...)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	t.Nil(cmd.Start())

	time.Sleep(testSecond / 2)
	t.Nil(t.NoErrFile(os.Create(filen)).Close())
	t.Cleanup(func() { os.Remove(filen) })
	if !isWindows {
		lnUnix := t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "unix", unixn))
		defer lnUnix.Close()
	}
	lnTCP = t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "tcp", lnTCP.Addr().String()))
	t.Cleanup(func() { lnTCP.Close() })
	lnTCP4 = t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "tcp4", lnTCP4.Addr().String()))
	t.Cleanup(func() { lnTCP4.Close() })
	var callOK bool
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ok", http.StatusFound)
	})
	mux.HandleFunc("/ok", func(_ http.ResponseWriter, _ *http.Request) {
		callOK = true
	})
	ts.Start()

	t.Match(cmd.Wait(), `exit status 42`)
	stdout := cmd.Stdout.(*bytes.Buffer).String()
	stderr := cmd.Stderr.(*bytes.Buffer).String()
	t.Equal(strings.TrimSpace(stdout), "A=10 B=20 C=31")
	t.Contains(stderr, "Ready:")

	t.True(callOK)
}

func TestSmoke1(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	var logn, filen, fileURI, unixn string
	if os.Getenv("GO_WANT_HELPER_PROCESS") == "" { // don't do this again in subprocess
		logf := t.NoErrFile(os.CreateTemp(t.TempDir(), "gotest"))
		logn = logf.Name()
		defer os.Remove(logn)
		defer logf.Close()
		filen = t.TempPath()
		fileURI = t.FileURI(filen)
		unixn = t.TempPath()
	}

	lnTCP := t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0"))
	t.Nil(lnTCP.Close())
	lnTCP4 := t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0"))
	t.Nil(lnTCP4.Close())
	mux := http.NewServeMux()
	ts := httptest.NewUnstartedServer(mux)
	t.Cleanup(ts.Close)

	args := []string{
		"-env", "testdata/env1.ini",
		"-template", "testdata/src1.tmpl",
		"-no-overwrite",
		"-wait", fileURI,
		"-wait", "tcp://" + lnTCP.Addr().String(),
		"-wait", "tcp4://" + lnTCP4.Addr().String(),
		"-wait", "http://" + ts.Listener.Addr().String() + "/redirect",
		"-timeout", testSecond.String(),
		"-wait-retry-interval", (testSecond / 10).String(),
		"-stderr", logn,
	}
	if !isWindows {
		args = append(args, "-wait", "unix://"+unixn)
	}
	args = append(args, shellCmd...)
	cmd := testexec.Func(t, main, args...)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	t.Nil(cmd.Start())

	time.Sleep(testSecond / 2)
	t.Nil(t.NoErrFile(os.Create(filen)).Close())
	t.Cleanup(func() { os.Remove(filen) })
	if !isWindows {
		lnUnix := t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "unix", unixn))
		defer lnUnix.Close()
	}
	lnTCP = t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "tcp", lnTCP.Addr().String()))
	t.Cleanup(func() { lnTCP.Close() })
	lnTCP4 = t.NoErrListen((&net.ListenConfig{}).Listen(t.Context(), "tcp4", lnTCP4.Addr().String()))
	t.Cleanup(func() { lnTCP4.Close() })
	var callOK bool
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ok", http.StatusFound)
	})
	mux.HandleFunc("/ok", func(_ http.ResponseWriter, _ *http.Request) {
		callOK = true
	})
	ts.Start()

	t.Match(cmd.Wait(), `exit status 42`)
	stdout := cmd.Stdout.(*bytes.Buffer).String()
	stderr := cmd.Stderr.(*bytes.Buffer).String()
	t.Equal(strings.TrimSpace(stdout), "A=10 B=20 C=31")
	t.Contains(stderr, "Ready:")

	t.True(callOK)
}

func TestSmoke2(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	if isWindows {
		t.Skip("TestSmoke2 uses Unix-specific features not supported on Windows")
	}

	dstDir := t.TempPath()
	if strings.Contains(dstDir, "/gotest") { // protect in case of bug in TempPath
		defer os.RemoveAll(dstDir)
	}
	mux := http.NewServeMux()
	ts := httptest.NewUnstartedServer(mux)
	t.Cleanup(ts.Close)

	cmd := testexec.Func(t, main,
		"-env", "https://"+ts.Listener.Addr().String()+"/ini",
		"-multiline",
		"-env-section", "Vars",
		"-env-header", "User: env",
		"-env-header", "testdata/secret.hdr",
		"-template", "testdata/src2:"+dstDir,
		"-delims", "<<:>>",
		"-wait", "https://"+ts.Listener.Addr().String()+"/redirect",
		"-wait-http-header", "User: wait",
		"-wait-http-header", "testdata/secret.hdr",
		"-skip-tls-verify",
		"-wait-http-skip-redirect",
		"-wait-http-status-code", "302",
		"-wait-http-status-code", "307",
		"-timeout", testSecond.String(),
		"-wait-retry-interval", (testSecond / 10).String(),
		"sh", "-c", `
			exec </dev/null 2>/dev/null
			echo $$
			trap ''                          HUP QUIT ABRT ALRM TERM
			trap 'echo INT; exec >/dev/null' INT
			sleep 10 >/dev/null &
			while ! wait; do :; done
			exit 42
			`,
	)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	t.Nil(cmd.Start())

	time.Sleep(testSecond / 2)
	var callINI, callRedirect bool
	mux.HandleFunc("/ini", func(w http.ResponseWriter, r *http.Request) {
		callINI = true
		t.Equal(r.Header.Get("User"), "env")
		t.Equal(r.Header.Get("Pass"), "Secret")
		f, err := os.Open("testdata/env2.ini")
		t.Nil(err)
		t.NoErr(io.Copy(w, f))
		t.Nil(f.Close())
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		callRedirect = true
		t.Equal(r.Header.Get("User"), "wait")
		t.Equal(r.Header.Get("Pass"), "Secret")
		http.Redirect(w, r, "/nosuch", http.StatusFound)
	})
	ts.StartTLS()

	time.Sleep(testSecond)
	t.Nil(cmd.Process.Signal(syscall.SIGINT))
	t.Nil(cmd.Process.Signal(syscall.SIGTERM))
	time.Sleep(testSecond)
	t.Nil(cmd.Process.Kill())

	t.Match(cmd.Wait(), `signal: killed`)
	stdout := cmd.Stdout.(*bytes.Buffer).String()
	stderr := cmd.Stderr.(*bytes.Buffer).String()
	t.Log(stderr)
	parts := strings.SplitN(stdout, "\n", 2)
	t.Must(t.Len(parts, 2))

	childPID := t.NoErrInt(strconv.Atoi(parts[0]))
	child, err := os.FindProcess(childPID)
	t.Nil(err)
	time.Sleep(testSecond / 2) // wait for OS cleanup after forwarding SIGKILL to child on Linux
	err = child.Kill()
	if err != nil {
		t.Match(err, `process already finished`)
	}
	t.Nil(child.Release())

	t.Equal(parts[1], "INT\n")

	t.True(callINI)
	t.True(callRedirect)

	buf := t.NoErrBuf(os.ReadFile(dstDir + "/abc"))
	t.Equal(string(buf), "A=10 B=20 C=32\n    777\n")
	buf = t.NoErrBuf(os.ReadFile(dstDir + "/subdir/func"))
	t.Equal(string(buf), "abc exists\nexample.com\nTrue!False!\nJSON value\n0369\n")
}

func TestMySQLDSN(tt *testing.T) {
	tt.Parallel()

	tests := []struct {
		url  string
		want string
	}{
		{"mysql://user:pass@127.0.0.1:3306/dbname", "user:pass@tcp(127.0.0.1:3306)/dbname"},
		{"mysql://us%40er:p%40s%2Fs%25@127.0.0.1:3306/dbname", "us@er:p@s/s%@tcp(127.0.0.1:3306)/dbname"},
		{"mysql://user:pass@db/db%2Fname?timeout=1s&loc=US%2FPacific", "user:pass@tcp(db)/db%2Fname?timeout=1s&loc=US%2FPacific"},
		{"mysql://user@db/", "user:@tcp(db)/"},
		{"mysql://db", ":@tcp(db)/"},
	}
	for _, tc := range tests {
		tt.Run(tc.url, func(tt *testing.T) {
			tt.Parallel()
			t := checkT(tt)
			u, err := urlpkg.Parse(tc.url)
			t.Nil(err)
			t.Equal(mysqlDSN(u), tc.want)
		})
	}
}

func TestFailedWaitMySQL(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	out, err := testexec.Func(t, main,
		"-wait", "mysql://127.0.0.1:1",
		"-timeout", "0.1s",
	).CombinedOutput()
	t.Match(err, "exit status 123")
	t.Match(out, "timed out")
}

func TestPostgresConfig(tt *testing.T) {
	tt.Parallel()

	tests := []struct {
		query        string
		caCertPath   string
		wantMode     pq.SSLMode
		wantRootCert string
	}{
		{"", "", "prefer", ""},
		{"", "ca.pem", "verify-full", "ca.pem"},
		{"?sslrootcert=url.pem", "", "verify-full", "url.pem"},
		{"?sslrootcert=url.pem", "ca.pem", "verify-full", "url.pem"},
		{"?sslmode=disable", "ca.pem", "disable", ""},
		{"?sslmode=require", "", "require", ""},
		{"?sslmode=require", "ca.pem", "require", ""},
		{"?sslmode=verify-ca", "ca.pem", "verify-ca", "ca.pem"},
		{"?sslmode=verify-full", "", "verify-full", ""},
		{"?sslmode=verify-full", "ca.pem", "verify-full", "ca.pem"},
	}
	for _, tc := range tests {
		tt.Run(tc.query+" "+tc.caCertPath, func(tt *testing.T) {
			tt.Parallel()
			t := checkT(tt)
			u, err := urlpkg.Parse("postgres://user:pass@db/dbname" + tc.query)
			t.Nil(err)
			pgCfg, err := postgresConfig(waitConfig{caCertPath: tc.caCertPath}, u)
			t.Nil(err)
			t.Equal(pgCfg.SSLMode, tc.wantMode)
			t.Equal(pgCfg.SSLRootCert, tc.wantRootCert)
		})
	}
}

func TestPostgresConfig_env(tt *testing.T) { //nolint:paralleltest // Uses t.Setenv.
	t := checkT(tt)
	t.Setenv("PGSSLMODE", "disable")

	u, err := urlpkg.Parse("postgres://user:pass@db/dbname")
	t.Nil(err)
	pgCfg, err := postgresConfig(waitConfig{caCertPath: "ca.pem"}, u)
	t.Nil(err)
	t.Equal(pgCfg.SSLMode, pq.SSLModeDisable)
}

func TestBadWaitPostgres(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	out, err := testexec.Func(t, main,
		"-wait", "postgres://user:s3cret@127.0.0.1:1/?sslmode=bad",
	).CombinedOutput()
	t.Match(err, "exit status 123")
	t.Match(out, "Failed to wait: .*sslmode")
	t.NotMatch(out, "s3cret")
}

func TestWaitRedactsPassword(tt *testing.T) {
	tt.Parallel()

	for _, scheme := range []string{"tcp", "http", "amqp", "mysql", "postgres", "postgresql"} {
		tt.Run(scheme, func(tt *testing.T) {
			tt.Parallel()
			t := checkT(tt)
			out, err := testexec.Func(t, main,
				"-wait", scheme+"://user:s3cret@127.0.0.1:1",
				"-timeout", "0.5s",
			).CombinedOutput()
			t.Match(err, "exit status 123")
			t.Match(out, "Waiting for "+scheme+"://user:xxxxx@")
			t.Match(out, "timed out: "+scheme+"://user:xxxxx@")
			t.NotMatch(out, "s3cret")
		})
	}
}

func TestWaitRedactsPassword_query(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	out, err := testexec.Func(t, main,
		"-wait", "postgres://user@127.0.0.1:1/?password=s3cret",
		"-timeout", "0.5s",
	).CombinedOutput()
	t.Match(err, "exit status 123")
	t.Match(out, `Waiting for postgres://user@127.0.0.1:1/\?password=xxxxx`)
	t.Match(out, `timed out: postgres://user@127.0.0.1:1/\?password=xxxxx`)
	t.NotMatch(out, "s3cret")
}

func TestBadWaitSchemeRedactsPassword(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	out, err := testexec.Func(t, main,
		"-wait", "tcp://user:s3cret@db:5432",
		"-wait", "bad://user:s3cret@db",
	).CombinedOutput()
	t.Match(err, "exit status 2")
	t.Match(out, "tcp://user:xxxxx@db:5432 bad://user:xxxxx@db")
	t.NotMatch(out, "s3cret")
}

func TestWaitMySQL(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	mysqlURL := os.Getenv("DOCKERIZE_TEST_MYSQL_URL")
	if mysqlURL == "" {
		t.Skip("Skipping MySQL integration test: DOCKERIZE_TEST_MYSQL_URL not set")
	}

	args := make([]string, 0, 4+len(shellCmd))
	args = append(args, []string{"-wait", mysqlURL, "-timeout", "10s"}...)
	args = append(args, shellCmd...)
	cmd := testexec.Func(t, main, args...)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	t.Nil(cmd.Start())
	t.Match(cmd.Wait(), `exit status 42`)
}

func TestWaitPostgres(tt *testing.T) {
	tt.Parallel()
	t := checkT(tt)

	postgresURL := os.Getenv("DOCKERIZE_TEST_POSTGRES_URL")
	if postgresURL == "" {
		t.Skip("Skipping PostgreSQL integration test: DOCKERIZE_TEST_POSTGRES_URL not set")
	}

	args := make([]string, 0, 4+len(shellCmd))
	args = append(args, []string{"-wait", postgresURL, "-timeout", "10s"}...)
	args = append(args, shellCmd...)
	cmd := testexec.Func(t, main, args...)
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	t.Nil(cmd.Start())
	t.Match(cmd.Wait(), `exit status 42`)
}
