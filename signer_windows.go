//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// Reading who signed a program. This only reads the signature already inside the file;
// nothing is checked online and nothing is run.

var (
	crypt32                    = systemDLL("crypt32.dll")
	procCryptQueryObject       = crypt32.NewProc("CryptQueryObject")
	procCryptMsgGetParam       = crypt32.NewProc("CryptMsgGetParam")
	procCryptMsgClose          = crypt32.NewProc("CryptMsgClose")
	procCertFindCertificate    = crypt32.NewProc("CertFindCertificateInStore")
	procCertGetNameStringW     = crypt32.NewProc("CertGetNameStringW")
	procCertFreeCertificateCtx = crypt32.NewProc("CertFreeCertificateContext")
	procCertCloseStore         = crypt32.NewProc("CertCloseStore")
)

const (
	certQueryObjectFile        = 1
	certQueryContentEmbedPKCS7 = 1 << 10
	certQueryFormatBinary      = 1 << 1
	cmsgSignerInfoParam        = 6
	encodingX509PKCS7          = 0x00010001
	certFindSubjectCert        = 0x000B0000
	certNameSimpleDisplay      = 4
)

type cryptBlob struct {
	size uint32
	data *byte
}

type cryptAlgID struct {
	objID  *byte
	params cryptBlob
}

type cryptBitBlob struct {
	size   uint32
	data   *byte
	unused uint32
}

// certInfo mirrors CERT_INFO; only Issuer and SerialNumber are filled in.
type certInfo struct {
	version    uint32
	serial     cryptBlob
	sigAlg     cryptAlgID
	issuer     cryptBlob
	notBefore  [2]uint32
	notAfter   [2]uint32
	subject    cryptBlob
	keyAlg     cryptAlgID
	key        cryptBitBlob
	issuerUID  cryptBitBlob
	subjectUID cryptBitBlob
	extCount   uint32
	exts       uintptr
}

// signerInfoHead is the start of CMSG_SIGNER_INFO, which is all that's needed here.
type signerInfoHead struct {
	version uint32
	issuer  cryptBlob
	serial  cryptBlob
}

// signerName returns the company named on a file's embedded digital signature, or "".
func signerName(path string) string {
	if procCryptQueryObject.Find() != nil {
		return ""
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	var enc, content, format uint32
	var store, msg uintptr
	r, _, _ := procCryptQueryObject.Call(certQueryObjectFile, uintptr(unsafe.Pointer(p)), certQueryContentEmbedPKCS7, certQueryFormatBinary, 0,
		uintptr(unsafe.Pointer(&enc)), uintptr(unsafe.Pointer(&content)), uintptr(unsafe.Pointer(&format)),
		uintptr(unsafe.Pointer(&store)), uintptr(unsafe.Pointer(&msg)), 0)
	if r == 0 {
		return ""
	}
	defer procCertCloseStore.Call(store, 0)
	defer procCryptMsgClose.Call(msg)
	var size uint32
	if r, _, _ := procCryptMsgGetParam.Call(msg, cmsgSignerInfoParam, 0, 0, uintptr(unsafe.Pointer(&size))); r == 0 || size < uint32(unsafe.Sizeof(signerInfoHead{})) || size > 1<<20 {
		return ""
	}
	buf := make([]byte, size)
	if r, _, _ := procCryptMsgGetParam.Call(msg, cmsgSignerInfoParam, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); r == 0 {
		return ""
	}
	head := (*signerInfoHead)(unsafe.Pointer(&buf[0]))
	info := certInfo{issuer: head.issuer, serial: head.serial}
	ctx, _, _ := procCertFindCertificate.Call(store, encodingX509PKCS7, 0, certFindSubjectCert, uintptr(unsafe.Pointer(&info)), 0)
	if ctx == 0 {
		return ""
	}
	defer procCertFreeCertificateCtx.Call(ctx)
	name := make([]uint16, 256)
	n, _, _ := procCertGetNameStringW.Call(ctx, certNameSimpleDisplay, 0, 0, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	if n <= 1 {
		return ""
	}
	return syscall.UTF16ToString(name[:n])
}
