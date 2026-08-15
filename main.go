package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dsnet/compress/bzip2"
)

type artifact struct {
	Path      string
	SHA256    string
	Signature string
}

func main() {
	var (
		srcDir   string
		name     string
		outRoot  string
		projRoot string
		keepSrc  bool
		version  string
		sign     bool
		makeBz2  bool
	)

	flag.StringVar(&srcDir, "src", "", "Path to project directory (required)")
	flag.StringVar(&name, "name", "", "Project name (defaults to basename of -src)")
	flag.StringVar(&outRoot, "out", "publish", "Publish root directory")
	flag.StringVar(&projRoot, "projects", "projects", "Projects root directory (for moved source)")
	flag.BoolVar(&keepSrc, "keep", false, "Keep source in place")
	flag.StringVar(&version, "version", "dev", "Release version")
	flag.BoolVar(&sign, "sign", false, "Create detached ASCII-armored GPG signatures")
	flag.BoolVar(&makeBz2, "bz2", false, "Also create .tar.bz2 using pure-Go bzip2 compression")
	flag.Parse()

	if srcDir == "" {
		fail("missing -src")
	}

	absSrc, err := filepath.Abs(srcDir)
	check(err, "resolve src path")

	info, err := os.Stat(absSrc)
	if err != nil || !info.IsDir() {
		fail("source does not exist or is not a directory: %s", absSrc)
	}

	if name == "" {
		name = filepath.Base(filepath.Clean(absSrc))
	}
	if name == "" || name == "." || name == string(filepath.Separator) {
		fail("invalid project name: %q", name)
	}

	pubDir := filepath.Join(outRoot, name)
	hashRoot := filepath.Join(pubDir, "hash")

	for _, dir := range []string{
		pubDir,
		filepath.Join(hashRoot, "zip"),
		filepath.Join(hashRoot, "gzip"),
		filepath.Join(hashRoot, "bz2"),
		filepath.Join(hashRoot, "sha1"),
		filepath.Join(hashRoot, "sha256"),
	} {
		checkMkDir(dir)
	}

	fmt.Println("Packaging project...")

	zipTmp := name + ".zip"
	tgzTmp := name + ".tar.gz"
	check(createZip(absSrc, zipTmp), "create zip")
	check(createTarGz(absSrc, tgzTmp), "create tar.gz")

	tmpArtifacts := []string{zipTmp, tgzTmp}

	var bz2Tmp string
	if makeBz2 {
		bz2Tmp = name + ".tar.bz2"
		check(createTarBz2(absSrc, bz2Tmp), "create tar.bz2")
		tmpArtifacts = append(tmpArtifacts, bz2Tmp)
	}

	fmt.Println("Generating hashes...")

	for _, path := range tmpArtifacts {
		base := filepath.Base(path)
		kind := archiveKind(base)

		md5v, err := hashFile(path, md5.New())
		check(err, "md5 "+base)
		sha1v, err := hashFile(path, sha1.New())
		check(err, "sha1 "+base)
		sha256v, err := hashFile(path, sha256.New())
		check(err, "sha256 "+base)

		check(os.WriteFile(filepath.Join(hashRoot, kind, kind+"-md5.log"),
			[]byte(fmt.Sprintf("%s  %s\r\n", md5v, base)), 0o644), "write md5 log")

		check(os.WriteFile(filepath.Join(hashRoot, "sha1", kind+"-sha1.log"),
			[]byte(fmt.Sprintf("%s  %s\r\n", sha1v, base)), 0o644), "write sha1 log")

		check(os.WriteFile(filepath.Join(hashRoot, "sha256", kind+"-sha256.log"),
			[]byte(fmt.Sprintf("%s  %s\r\n", sha256v, base)), 0o644), "write sha256 log")
	}

	artifacts := make([]artifact, 0, len(tmpArtifacts))

	if sign {
		fmt.Println("Signing artifacts...")
		gpg, err := findTool("gpg.exe", "gpg")
		if err != nil {
			fail("signing requested but gpg was not found")
		}

		for _, path := range tmpArtifacts {
			check(run(gpg, "--armor", "--detach-sign", path), "sign "+path)
		}
	}

	fmt.Println("Publishing artifacts...")

	for _, path := range tmpArtifacts {
		base := filepath.Base(path)
		sha256v, err := hashFile(path, sha256.New())
		check(err, "sha256 "+base)

		dst := filepath.Join(pubDir, base)
		check(moveFile(path, dst), "publish "+base)

		a := artifact{Path: base, SHA256: sha256v}
		if sign {
			sigSrc := path + ".asc"
			sigDst := filepath.Join(pubDir, base+".asc")
			check(moveFile(sigSrc, sigDst), "publish signature "+base)
			a.Signature = base + ".asc"
		}
		artifacts = append(artifacts, a)
	}

	sort.Slice(artifacts, func(i, j int) bool {
		return artifacts[i].Path < artifacts[j].Path
	})

	check(writeManifest(pubDir, name, version, artifacts), "write manifest")

	if !keepSrc {
		checkMkDir(projRoot)
		dest := filepath.Join(projRoot, name)
		if exists(dest) {
			dest += "-" + time.Now().Format("20060102-150405")
		}
		check(moveDir(absSrc, dest), "move source")
		fmt.Printf("Source moved to: %s\n", dest)
	}

	fmt.Println("All done.")
	fmt.Printf("Published: %s\n", pubDir)
}

func archiveKind(name string) string {
	switch {
	case strings.HasSuffix(name, ".zip"):
		return "zip"
	case strings.HasSuffix(name, ".tar.gz"):
		return "gzip"
	case strings.HasSuffix(name, ".tar.bz2"):
		return "bz2"
	default:
		return "artifact"
	}
}

func createZip(srcDir, outPath string) error {
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	defer zw.Close()

	baseParent := filepath.Dir(srcDir)

	return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(baseParent, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		info, err := d.Info()
		if err != nil {
			return err
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = rel
		if d.IsDir() {
			header.Name += "/"
			_, err = zw.CreateHeader(header)
			return err
		}
		header.Method = zip.Deflate

		w, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}

		in, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(w, in)
		closeErr := in.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
}

func createTarGz(srcDir, outPath string) error {
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()

	gw := gzip.NewWriter(out)
	defer gw.Close()

	tw := tar.NewWriter(gw)
	defer tw.Close()

	return writeTarTree(tw, srcDir)
}

func createTar(srcDir, outPath string) error {
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()

	tw := tar.NewWriter(out)
	defer tw.Close()

	return writeTarTree(tw, srcDir)
}

func createTarBz2(srcDir, outPath string) error {
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}

	bw, err := bzip2.NewWriter(out, &bzip2.WriterConfig{
		Level: bzip2.BestSpeed,
	})
	if err != nil {
		_ = out.Close()
		return err
	}

	tw := tar.NewWriter(bw)

	if err := writeTarTree(tw, srcDir); err != nil {
		_ = tw.Close()
		_ = bw.Close()
		_ = out.Close()
		return err
	}
	if err := tw.Close(); err != nil {
		_ = bw.Close()
		_ = out.Close()
		return err
	}
	if err := bw.Close(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func writeTarTree(tw *tar.Writer, srcDir string) error {
	baseParent := filepath.Dir(srcDir)

	return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(baseParent, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		link := ""
		if info.Mode()&os.ModeSymlink != 0 {
			link, err = os.Readlink(path)
			if err != nil {
				return err
			}
		}

		hdr, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		hdr.Name = rel

		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		in, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, in)
		closeErr := in.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
}

func hashFile(path string, h interface {
	io.Writer
	Sum([]byte) []byte
	Reset()
}) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h.Reset()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func findTool(names ...string) (string, error) {
	exe, err := os.Executable()
	if err == nil {
		binDir := filepath.Join(filepath.Dir(exe), "bin")
		for _, name := range names {
			candidate := filepath.Join(binDir, name)
			if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
				return candidate, nil
			}
		}
	}

	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("tool not found: %s", strings.Join(names, ", "))
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func writeManifest(pubDir, name, version string, artifacts []artifact) error {
	path := filepath.Join(pubDir, "release.manifest")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := fmt.Fprintf(f, "project: %s\r\n", name); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(f, "version: %s\r\n", version); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(f, "built: %s\r\n\r\n", time.Now().UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	if _, err := fmt.Fprint(f, "artifacts:\r\n\r\n"); err != nil {
		return err
	}

	for _, a := range artifacts {
		if _, err := fmt.Fprintf(f, "- file: %s\r\n", a.Path); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(f, "  sha256: %s\r\n", a.SHA256); err != nil {
			return err
		}
		if a.Signature != "" {
			if _, err := fmt.Fprintf(f, "  signature: %s\r\n", a.Signature); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprint(f, "  signature: none\r\n"); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprint(f, "\r\n"); err != nil {
			return err
		}
	}

	return nil
}

func moveFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := in.Close(); err != nil {
		return err
	}

	return os.Remove(src)
}

func moveDir(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	if err := copyDir(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)

		info, err := d.Info()
		if err != nil {
			return err
		}

		if d.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}

		if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}

		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported file type: %s", path)
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}

		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}

		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		return os.Chtimes(target, info.ModTime(), info.ModTime())
	})
}

func checkMkDir(path string) {
	check(os.MkdirAll(path, 0o755), "mkdir "+path)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func check(err error, msg string) {
	if err != nil {
		fail("%s: %v", msg, err)
	}
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "ERR: "+format+"\n", a...)
	os.Exit(1)
}
