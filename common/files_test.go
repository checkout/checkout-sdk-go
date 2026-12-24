package common

import (
	"bytes"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"io/ioutil"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tempUploadFile(t *testing.T, pattern string, content []byte) string {
	t.Helper()
	file, err := ioutil.TempFile("", pattern)
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Remove(file.Name()) })
	_, err = file.Write(content)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	return file.Name()
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))))
	return buf.Bytes()
}

// apngBytes returns an animated PNG: a PNG whose first chunk after IHDR is acTL.
func apngBytes(t *testing.T) []byte {
	t.Helper()
	plain := pngBytes(t)
	actl := []byte{0, 0, 0, 8, 'a', 'c', 'T', 'L', 0, 0, 0, 1, 0, 0, 0, 0}
	crc := crc32.ChecksumIEEE(actl[4:])
	actl = append(actl, byte(crc>>24), byte(crc>>16), byte(crc>>8), byte(crc))
	out := append([]byte{}, plain[:33]...)
	out = append(out, actl...)
	return append(out, plain[33:]...)
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	content, err := ioutil.ReadFile(path)
	require.NoError(t, err)
	return content
}

// uploadedPart returns the file part of a built upload request: its headers and content, and the
// purpose field.
func uploadedPart(t *testing.T, request *FileUploadRequest) (map[string][]string, []byte, string) {
	t.Helper()
	_, params, err := mime.ParseMediaType(request.W.FormDataContentType())
	require.NoError(t, err)
	reader := multipart.NewReader(bytes.NewReader(request.B.Bytes()), params["boundary"])

	var header map[string][]string
	var content []byte
	var purpose string
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		data, err := ioutil.ReadAll(part)
		require.NoError(t, err)
		switch part.FormName() {
		case "file":
			header, content = part.Header, data
		case "purpose":
			purpose = string(data)
		}
	}
	require.NotNil(t, header, "file part")
	return header, content, purpose
}

// TestBuildFileUploadRequestSetsTheContentTypeOfTheFile checks the Content-Type of the file part
// for the file types the upload endpoints accept (JPEG, PNG and PDF), and that the whole file is
// sent.
func TestBuildFileUploadRequestSetsTheContentTypeOfTheFile(t *testing.T) {
	largePdf := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("0123456789abcdef"), 1024)...)
	cases := []struct {
		name        string
		path        string
		contentType string
	}{
		{name: "jpeg", path: filepath.Join("..", "test", "checkout.jpeg"), contentType: "image/jpeg"},
		{name: "pdf", path: filepath.Join("..", "test", "checkout.pdf"), contentType: "application/pdf"},
		{name: "png", path: tempUploadFile(t, "upload-*.png", pngBytes(t)), contentType: "image/png"},
		{name: "jpeg without extension", path: tempUploadFile(t, "upload-*", readFile(t, filepath.Join("..", "test", "checkout.jpeg"))), contentType: "image/jpeg"},
		{name: "pdf larger than the detection window", path: tempUploadFile(t, "upload-*.pdf", largePdf), contentType: "application/pdf"},
		{name: "animated png", path: tempUploadFile(t, "upload-*.png", apngBytes(t)), contentType: "image/vnd.mozilla.apng"},
		{name: "pdf after a line feed", path: tempUploadFile(t, "upload-*.pdf", []byte("\n%PDF-1.4\n%x\n")), contentType: "application/pdf"},
		{name: "pdf after a byte order mark", path: tempUploadFile(t, "upload-*.pdf", []byte("\xEF\xBB\xBF%PDF-1.4\n%x\n")), contentType: "application/pdf"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			request, err := BuildFileUploadRequest(&File{File: tc.path, Purpose: DisputesEvidence})
			require.NoError(t, err)

			header, content, purpose := uploadedPart(t, request)

			assert.Equal(t, tc.contentType, textprotoGet(header, "Content-Type"))
			assert.Equal(t, readFile(t, tc.path), content, "the whole file is sent")
			assert.Equal(t, string(DisputesEvidence), purpose)
			assert.Contains(t, textprotoGet(header, "Content-Disposition"), `filename="`+filepath.Base(tc.path)+`"`)
		})
	}
}

// TestBuildFileUploadRequestOtherFileTypes records the Content-Type sent for file types the
// upload endpoints do not accept.
func TestBuildFileUploadRequestOtherFileTypes(t *testing.T) {
	cases := []struct {
		name        string
		content     []byte
		contentType string
	}{
		{name: "plain text", content: []byte("plain text upload\n"), contentType: "text/plain; charset=utf-8"},
		{name: "html", content: []byte("<html><body>upload</body></html>"), contentType: "text/html; charset=utf-8"},
		{name: "empty", content: []byte{}, contentType: "text/plain; charset=utf-8"},
		{name: "pdf after a carriage return and line feed", content: []byte("\r\n%PDF-1.4\n"), contentType: "text/plain; charset=utf-8"},
		{name: "pdf after a byte order mark and a line feed", content: []byte("\xEF\xBB\xBF\n%PDF-1.4\n"), contentType: "text/plain; charset=utf-8"},
		{name: "binary", content: []byte{0x00, 0x01, 0x02, 0x03, 0xfe, 0xff}, contentType: "application/octet-stream"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := tempUploadFile(t, "upload-*", tc.content)
			request, err := BuildFileUploadRequest(&File{File: path, Purpose: DisputesEvidence})
			require.NoError(t, err)

			header, content, _ := uploadedPart(t, request)

			assert.Equal(t, tc.contentType, textprotoGet(header, "Content-Type"))
			assert.Equal(t, tc.content, content)
		})
	}
}

func TestBuildFileUploadRequestRefusesAMissingFile(t *testing.T) {
	_, err := BuildFileUploadRequest(&File{File: filepath.Join(os.TempDir(), "missing-upload-file.pdf"), Purpose: DisputesEvidence})
	assert.Error(t, err)
}

func textprotoGet(header map[string][]string, name string) string {
	for key, values := range header {
		if strings.EqualFold(key, name) && len(values) > 0 {
			return values[0]
		}
	}
	return ""
}
