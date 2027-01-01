package oss

import (
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/tx7do/go-utils/ossutil"
)

type GenerateFileNameType = ossutil.GenerateFileNameType

const (
	GenerateFileNameTypeUUID          = ossutil.GenerateFileNameTypeUUID
	GenerateFileNameTypeContentSHA256 = ossutil.GenerateFileNameTypeContentSHA256
	GenerateFileNameTypeHMACContent   = ossutil.GenerateFileNameTypeHMACContent
	GenerateFileNameTypeTimeBase      = ossutil.GenerateFileNameTypeTimeBase
)

const (
	BucketImages = ossutil.BucketImages
	BucketVideos = ossutil.BucketVideos
	BucketAudios = ossutil.BucketAudios
	BucketDocs   = ossutil.BucketDocs
	BucketFiles  = ossutil.BucketFiles
)

func ContentTypeToBucketName(contentType string) string {
	return ossutil.ContentTypeToBucketName(contentType)
}

func FileExtensionToBucketName(ext string) string {
	return ossutil.FileExtensionToBucketName(ext)
}

func ContentTypeToFileExtension(contentType string) string {
	ext := ossutil.ContentTypeToFileExtension(contentType)
	if ext != "" && !strings.HasPrefix(ext, ".") {
		return "." + ext
	}
	return ext
}

func DetectFileType(fileContent []byte) (mimeType, ext string) {
	return ossutil.DetectFileType(fileContent)
}

func GeneraUUIDFileName(fileExt string) string {
	return ossutil.GeneraUUIDFileName(fileExt)
}

func GeneraContentSHA265FileName(fileContent []byte, fileExt string) string {
	return ossutil.GeneraContentSHA265FileName(fileContent, fileExt)
}

func GenerateHMACContentFileName(secret []byte, fileContent []byte, fileExt string) string {
	return ossutil.GenerateHMACContentFileName(secret, fileContent, fileExt)
}

func GeneraTimeBaseFileName(fileExt string) string {
	return ossutil.GeneraTimeBaseFileName(fileExt)
}

func GenerateFileName(fileExt string, typ GenerateFileNameType) string {
	return ossutil.GenerateFileName(nil, fileExt, typ)
}

func GenerateObjectName(fileDirectory string, fileExt string, typ GenerateFileNameType) string {
	return ossutil.GenerateObjectName(fileDirectory, nil, fileExt, typ)
}

func EnsureObjectName(fileDirectory, sourceFileName, contentType string, typ GenerateFileNameType) string {
	return ossutil.EnsureObjectName(fileDirectory, sourceFileName, contentType, nil, typ)
}

func JoinObjectName(contentType string, filePath, fileName *string) (string, string) {
	return ossutil.JoinObjectName(contentType, filePath, fileName)
}

func JoinObjectUrl(endpoint, bucketName, objectName string) string {
	return ossutil.JoinObjectUrl(endpoint, bucketName, objectName)
}

func ReplaceEndpointHost(rawURL, host, endpoint string) string {
	return ossutil.ReplaceEndpointHost(rawURL, host, endpoint)
}

func ExtractFileExtension(fileName string) string {
	return ossutil.ExtractFileExtension(fileName)
}

func EnsureFileExtension(fileName, contentType string) string {
	return ossutil.EnsureFileExtension(fileName, contentType, nil)
}

// SetDownloadRange 设置 MinIO GetObjectOptions 的字节区间。
func SetDownloadRange(opts *minio.GetObjectOptions, start, end *int64) {
	if opts == nil {
		return
	}
	if start != nil && end != nil && *end >= *start {
		_ = opts.SetRange(*start, *end)
	} else if start != nil {
		_ = opts.SetRange(*start, 0)
	} else if end != nil {
		_ = opts.SetRange(0, *end)
	}
}
