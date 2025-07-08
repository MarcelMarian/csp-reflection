package minioClient

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-golang-app-template/cmd/apptemplate/customLogger"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Get the custom logger to record logs (singleton instance): JSON Logger by default
var customLog = LOG.GetCustomSlogger(os.Stdout)

type MinioConfig struct {
	Endpoint        string
	AccessKeyid     string
	SecretAccessKey string
	UseSsl          bool
	ContentType     string
	Location        string
}

var defaultEndpoint = "127.0.0.1:9000"
var defaultAccessKeyID = ""
var defaultSecretAccessKey = ""
var defaultUseSSL = false
var defaultLocation = "default"
var defaultContentType = ""
var defaultTmpfsLimitMB int32 = 1

var (
	errorMsgEmptyInput     = "Empty Input"
	errorMsgFileNameFormat = "FileName format error"
)
var maxBufferFileSize int32 = 1024 * 1024 * 1024 //Buffer file size limit in /mnt/data, default is 1GB
var maxTmpBufferFileUnit int32 = 1024 * 1024     //BUffer file size limit Unit value is 1MB
var tmpfsFolder = "/tmp/%s"
var mntDataFolder = "/data/%s"

var minioClient *minio.Client

func InitMinioClient(minioConfig *MinioConfig, TmpfsLimitMB int32) {
	var err error
	defaultEndpoint = minioConfig.Endpoint
	defaultAccessKeyID = minioConfig.AccessKeyid
	defaultSecretAccessKey = minioConfig.SecretAccessKey
	defaultUseSSL = minioConfig.UseSsl
	defaultLocation = minioConfig.Location
	defaultContentType = minioConfig.ContentType
	defaultTmpfsLimitMB = TmpfsLimitMB

	// Initialize minio client object.
	minioClient, err = minio.New(defaultEndpoint,
		&minio.Options{
			Creds: credentials.NewStaticV4(defaultAccessKeyID,
				defaultSecretAccessKey,
				""),
			Secure: defaultUseSSL,
		})

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "connect minio server error: %v", err)
	}
}

func makeBucket(bucketName string) error {

	ctx := context.Background()

	err := minioClient.MakeBucket(ctx,
		bucketName,
		minio.MakeBucketOptions{Region: defaultLocation})
	if err != nil {
		// Check to see if there is this bucket
		exists, errBucketExists := minioClient.BucketExists(ctx, bucketName)
		if errBucketExists == nil && exists {
			customLog.PrintLogf(LOG.DebugLevel, "We already own %s", bucketName)
		} else {
			customLog.PrintLogf(LOG.ErrLevel, "makeBucket error: %v", err)
		}
	} else {
		customLog.PrintLogf(LOG.DebugLevel, "Successfully created %s", bucketName)
	}

	return err
}

func StatsObject(bucketName, objectName string) (minio.ObjectInfo, error) {
	return minioClient.StatObject(context.Background(), bucketName, objectName, minio.StatObjectOptions{})
}

func PutObject(bucketName, objectName, filePath string) error {

	ctx := context.Background()
	exists, errBucketExists := minioClient.BucketExists(ctx, bucketName)
	if errBucketExists == nil && !exists {
		customLog.PrintLogf(LOG.InfoLevel, "Bucket not exist, create %s", bucketName)
		if err := makeBucket(bucketName); err != nil {
		}
	}

	// Upload the zip file with FPutObject
	_, err := minioClient.FPutObject(ctx,
		bucketName,
		objectName,
		filePath,
		minio.PutObjectOptions{ContentType: defaultContentType})
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "putObject error: %v", err)
	}

	return err
}

func GetObject(bucketName, objectName string) (*minio.Object, error) {
	return minioClient.GetObject(context.Background(), bucketName, objectName, minio.GetObjectOptions{})
}

func CloseObject(object *minio.Object) {
	object.Close()
}

func ListAllBuckets() ([]minio.BucketInfo, error) {
	ctx := context.Background()

	buckets, err := minioClient.ListBuckets(ctx)
	if err != nil {
		return make([]minio.BucketInfo, 0), err
	}

	return buckets, nil
}

func ListAllObjects(bucket minio.BucketInfo) <-chan minio.ObjectInfo {
	ctx := context.Background()

	objectCh := minioClient.ListObjects(ctx, bucket.Name, minio.ListObjectsOptions{
		Prefix:    "",
		Recursive: true,
	})

	return objectCh
}

func IsEmptyBucket(bucket string) bool {
	var bucketinfo minio.BucketInfo
	bucketinfo.Name = bucket

	objectCh := ListAllObjects(bucketinfo)

	count := 0
	for range objectCh {
		count++
	}
	return count == 0
}

func RemoveObject(bucketName, objectName string) error {

	ctx := context.Background()
	opts := minio.RemoveObjectOptions{
		GovernanceBypass: true,
		VersionID:        "",
	}

	_, err := StatsObject(bucketName, objectName)

	if err != nil {
		customLog.PrintLogf(LOG.WarnLevel, "statsObject bucket %s, object %s in removeObject error: %v", bucketName, objectName, err)
		return err
	}

	// Remove the object
	err = minioClient.RemoveObject(ctx, bucketName, objectName, opts)
	if err != nil {
		customLog.PrintLogf(LOG.WarnLevel, "removeObject bucket %s, object %s error: %v", bucketName, objectName, err)
	}

	customLog.PrintLogf(LOG.DebugLevel, "Successfully remove bucket %s object %s", bucketName, objectName)

	return err
}

func RemoveBucket(bucketName string) error {

	// Remove the bucket
	err := minioClient.RemoveBucket(context.Background(), bucketName)
	if err != nil {
		customLog.PrintLogf(LOG.WarnLevel, "removeBucket bucket %s error: %v", bucketName, err)
	} else {
		customLog.PrintLogf(LOG.DebugLevel, "Successfully Remove Bucket %s", bucketName)
	}

	return err
}

func getFolderFileNames(fileName string) (string, string) {
	// From the fileName, get the name of the folder where the file is located and the name of the file
	// Folder is used to check the authorization
	folder, file := filepath.Split(fileName)

	folder = strings.TrimPrefix(folder, "/")
	folder = strings.TrimSuffix(folder, "/")

	return folder, file
}

func getBucketObjectNames(fileName string) (string, string) {
	// From the fileName, get the name of the bucket and the object according to the prefix method used by MinIO
	// https://min.io/docs/minio/container/administration/concepts.html#can-i-organize-objects-in-a-folder-structure-within-buckets
	filename := strings.TrimPrefix(fileName, "/") // If exists, delete leading '/'
	parts := strings.Split(filename, "/")
	bucket := parts[0]

	// Delete 1st element of parts[]
	copy(parts[0:], parts[1:])
	parts[len(parts)-1] = ""
	parts = parts[:len(parts)-1]
	object := strings.Join(parts, "/")

	return bucket, object
}

func CacheFileToLocal(fileName string) (string, error) {

	var filePath string

	if fileName == "" || fileName == "/" {
		return "", fmt.Errorf("%s", errorMsgEmptyInput)
	} else if !filepath.IsAbs(fileName) {
		return "", fmt.Errorf("%s", errorMsgFileNameFormat)
	}

	folderStr, fileStr := getFolderFileNames(fileName)
	if fileStr == "*" || folderStr == "*" {
		return "", fmt.Errorf("%s", errorMsgFileNameFormat)
	}

	bucketName, objectName := getBucketObjectNames(fileName)
	objInfo, err := minioClient.StatObject(context.Background(), bucketName, objectName, minio.GetObjectOptions{})

	if err != nil {
		return "", err
	}

	object, err := minioClient.GetObject(context.Background(), bucketName, objectName, minio.GetObjectOptions{})

	if err != nil {
		return "", err
	}
	defer object.Close()

	if objInfo.Size <= int64(defaultTmpfsLimitMB*maxTmpBufferFileUnit) {
		filePath = fmt.Sprintf(tmpfsFolder, fileStr)
	} else if objInfo.Size <= int64(maxBufferFileSize) {
		filePath = fmt.Sprintf(mntDataFolder, fileStr)
	}

	localFile, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer localFile.Close()

	if _, err := io.Copy(localFile, object); err != nil {
		return "", err
	}

	return filePath, nil
}
