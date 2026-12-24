package common

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"time"

	"github.com/checkout/checkout-sdk-go/v3/errors"
)

// Purpose is the purpose of a file upload. The Accounts values are the purposes the onboarding
// upload endpoints accept (PlatformsFileUpload), except Identification, noted below.
type Purpose string

const (
	// Disputes
	// DisputesEvidence is for disputes evidence; the Accounts onboarding upload endpoints do not
	// accept it.
	DisputesEvidence Purpose = "dispute_evidence"

	// Accounts
	AdditionalDocument           Purpose = "additional_document"
	ArticlesOfAssociation        Purpose = "articles_of_association"
	BankVerification             Purpose = "bank_verification"
	CertifiedAuthorisedSignatory Purpose = "certified_authorised_signatory"
	CompanyOwnership             Purpose = "company_ownership"
	CompanyVerification          Purpose = "company_verification"
	FinancialVerification        Purpose = "financial_verification"
	// Identification is not an onboarding upload purpose: it is not among the values
	// PlatformsFileUpload defines.
	//
	// Deprecated: not accepted by the Accounts onboarding upload endpoints. Use IdentityVerification.
	Identification            Purpose = "identification"
	IdentityVerification      Purpose = "identity_verification"
	TaxVerification           Purpose = "tax_verification"
	ProofOfLegality           Purpose = "proof_of_legality"
	ProofOfPrincipalAddress   Purpose = "proof_of_principal_address"
	ShareholderStructure      Purpose = "shareholder_structure"
	ProofOfResidentialAddress Purpose = "proof_of_residential_address"
	ProofOfRegistration       Purpose = "proof_of_registration"
)

type (
	FileUpload interface {
		GetFile() string
		GetPurpose() Purpose
		GetFieldName() string
	}

	File struct {
		File    string
		Purpose Purpose
	}

	FileUploadRequest struct {
		W *multipart.Writer
		B *bytes.Buffer
	}

	FileResponse struct {
		HttpMetadata HttpMetadata
		Id           string          `json:"id,omitempty"`
		Filename     string          `json:"filename,omitempty"`
		Purpose      Purpose         `json:"purpose,omitempty"`
		Size         uint64          `json:"size,omitempty"`
		UploadedOn   *time.Time      `json:"uploaded_on,omitempty"`
		Links        map[string]Link `json:"_links"`
	}
)

func BuildFileUploadRequest(upload FileUpload) (*FileUploadRequest, error) {
	if err := validateFile(upload); err != nil {
		return nil, err
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	defer writer.Close()

	file, err := os.Open(upload.GetFile())
	if err != nil {
		return nil, err
	}
	defer file.Close()

	contentType, err := detectContentType(file)
	if err != nil {
		return nil, err
	}

	part, err := createFormFile(writer, upload.GetFieldName(), filepath.Base(file.Name()), contentType)
	if err != nil {
		return nil, err
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return nil, err
	}

	err = writer.WriteField("purpose", string(upload.GetPurpose()))
	if err != nil {
		return nil, err
	}

	return &FileUploadRequest{
		W: writer,
		B: body,
	}, nil
}

// contentTypeSniffLen is the number of bytes net/http.DetectContentType considers.
const contentTypeSniffLen = 512

// detectContentType returns the MIME type of file from its first bytes: application/pdf for a
// PDF (see pdfSignatures), image/vnd.mozilla.apng for an animated PNG, otherwise what
// net/http.DetectContentType reports (image/jpeg and image/png for the other file types the
// upload endpoints accept). It rewinds file so that it is
// then sent in full.
func detectContentType(file io.ReadSeeker) (string, error) {
	head := make([]byte, contentTypeSniffLen)
	n, err := io.ReadFull(file, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	if isPdf(head[:n]) {
		return "application/pdf", nil
	}
	if isApng(head[:n]) {
		return "image/vnd.mozilla.apng", nil
	}
	return http.DetectContentType(head[:n]), nil
}

// pngSignature starts every PNG file.
var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// isApng reports whether head starts an animated PNG: a PNG whose first chunk after IHDR is acTL,
// which the SDK has always sent as image/vnd.mozilla.apng.
func isApng(head []byte) bool {
	return bytes.HasPrefix(head, pngSignature) && len(head) >= 41 && string(head[37:41]) == "acTL"
}

// pdfSignatures start a PDF file: the header at the first byte, or after one line feed or a UTF-8
// byte order mark, as the SDK has detected them before. net/http.DetectContentType knows the first
// only.
var pdfSignatures = [][]byte{[]byte("%PDF-"), []byte("\n%PDF-"), []byte("\xEF\xBB\xBF%PDF-")}

func isPdf(head []byte) bool {
	for _, signature := range pdfSignatures {
		if bytes.HasPrefix(head, signature) {
			return true
		}
	}
	return false
}

func validateFile(f FileUpload) error {
	if f.GetFile() == "" {
		return errors.BadRequestError("Invalid file name")
	}
	if f.GetPurpose() == "" {
		return errors.BadRequestError("Invalid purpose")
	}

	return nil
}

func createFormFile(w *multipart.Writer, fieldName string, fileName string, contentType string) (io.Writer, error) {
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`,
		EscapeQuotes(fieldName),
		EscapeQuotes(fileName)))
	h.Set("Content-Type", EscapeQuotes(contentType))

	return w.CreatePart(h)
}

func (f *File) GetFile() string {
	return f.File
}

func (f *File) GetPurpose() Purpose {
	return f.Purpose
}

func (f *File) GetFieldName() string {
	return "file"
}
