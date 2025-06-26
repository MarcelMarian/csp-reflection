package minioClient

import (
	"context"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockMinioClient is a mock implementation of the MinIO client
type MockMinioClient struct {
	mock.Mock
}

func (m *MockMinioClient) MakeBucket(ctx context.Context, bucketName string, opts minio.MakeBucketOptions) error {
	args := m.Called(ctx, bucketName, opts)
	return args.Error(0)
}

func (m *MockMinioClient) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	args := m.Called(ctx, bucketName)
	return args.Bool(0), args.Error(1)
}

func (m *MockMinioClient) FPutObject(ctx context.Context, bucketName, objectName, filePath string, opts minio.PutObjectOptions) (minio.UploadInfo, error) {
	args := m.Called(ctx, bucketName, objectName, filePath, opts)
	return minio.UploadInfo{}, args.Error(1)
}

func (m *MockMinioClient) GetObject(ctx context.Context, bucketName, objectName string, opts minio.GetObjectOptions) (*minio.Object, error) {
	args := m.Called(ctx, bucketName, objectName, opts)
	return &minio.Object{}, args.Error(1)
}

func (m *MockMinioClient) StatObject(ctx context.Context, bucketName, objectName string, opts minio.StatObjectOptions) (minio.ObjectInfo, error) {
	args := m.Called(ctx, bucketName, objectName, opts)
	return minio.ObjectInfo{}, args.Error(1)
}

func (m *MockMinioClient) ListBuckets(ctx context.Context) ([]minio.BucketInfo, error) {
	args := m.Called(ctx)
	return []minio.BucketInfo{}, args.Error(1)
}

func (m *MockMinioClient) ListObjects(ctx context.Context, bucketName string, opts minio.ListObjectsOptions) <-chan minio.ObjectInfo {
	m.Called(ctx, bucketName, opts)
	ch := make(chan minio.ObjectInfo)
	go func() {
		ch <- minio.ObjectInfo{}
		close(ch)
	}()
	return ch
}

func (m *MockMinioClient) RemoveObject(ctx context.Context, bucketName, objectName string, opts minio.RemoveObjectOptions) error {
	args := m.Called(ctx, bucketName, objectName, opts)
	return args.Error(0)
}

func (m *MockMinioClient) RemoveBucket(ctx context.Context, bucketName string) error {
	args := m.Called(ctx, bucketName)
	return args.Error(0)
}

func TestInitMinioClient(t *testing.T) {
	/*conf := MinioStruct{
		Endpoint:        "127.0.0.1:9000",
		AccessKeyid:     "accessKey",
		SecretAccessKey: "secretKey",
		UseSsl:          false,
		Location:        "us-east-1",
	}
	*/
	Endpoint := "127.0.0.1:9000"
	AccessKeyid := "accessKey"
	SecretAccessKey := "secretKey"
	UseSsl := false
	ContentType := ""
	Location := "us-east-1"

	InitMinioClient(Endpoint, AccessKeyid, SecretAccessKey, ContentType, Location, UseSsl)

	assert.Equal(t, defaultEndpoint, Endpoint)
	assert.Equal(t, defaultAccessKeyID, AccessKeyid)
	assert.Equal(t, defaultSecretAccessKey, SecretAccessKey)
	assert.Equal(t, defaultUseSSL, UseSsl)
	assert.Equal(t, defaultLocation, Location)
}

// Need make mock Minio Client work

func TestMakeBucket(t *testing.T) {
	var ctx context.Context
	var opts minio.MakeBucketOptions

	mockMinio := new(MockMinioClient)

	mockMinio.On("MakeBucket", mock.Anything, "test-bucket", mock.Anything).Return(nil)
	mockMinio.On("BucketExists", mock.Anything, "test-bucket").Return(true, nil)

	err := mockMinio.MakeBucket(ctx, "test-bucket", opts)
	assert.NoError(t, err)

	result, _ := mockMinio.BucketExists(ctx, "test-bucket")
	assert.True(t, result)
	mockMinio.AssertExpectations(t)
}

func TestStatsObject(t *testing.T) {
	var ctx context.Context
	var opts minio.StatObjectOptions

	mockMinio := new(MockMinioClient)

	mockMinio.On("StatObject", mock.Anything, "test-bucket", "test-object", mock.Anything).Return(minio.ObjectInfo{}, nil)

	_, err := mockMinio.StatObject(ctx, "test-bucket", "test-object", opts)
	assert.NoError(t, err)
	mockMinio.AssertExpectations(t)
}

func TestPutObject(t *testing.T) {
	var ctx context.Context
	var opts minio.MakeBucketOptions
	var putOpts minio.PutObjectOptions

	mockMinio := new(MockMinioClient)

	mockMinio.On("BucketExists", mock.Anything, "test-bucket").Return(false, nil)
	mockMinio.On("MakeBucket", mock.Anything, "test-bucket", mock.Anything).Return(nil)
	mockMinio.On("FPutObject", mock.Anything, "test-bucket", "test-object", "test-file", mock.Anything).Return(minio.UploadInfo{}, nil)

	result, _ := mockMinio.BucketExists(ctx, "test-bucket")
	assert.False(t, result)

	err := mockMinio.MakeBucket(ctx, "test-bucket", opts)
	assert.NoError(t, err)

	_, err2 := mockMinio.FPutObject(ctx, "test-bucket", "test-object", "test-file", putOpts)
	assert.NoError(t, err2)

	mockMinio.AssertExpectations(t)
}

func TestGetObject(t *testing.T) {
	var ctx context.Context
	var opts minio.GetObjectOptions

	mockMinio := new(MockMinioClient)
	mockMinio.On("GetObject", mock.Anything, "test-bucket", "test-object", mock.Anything).Return(&minio.Object{}, nil)

	_, err := mockMinio.GetObject(ctx, "test-bucket", "test-object", opts)
	assert.NoError(t, err)

	mockMinio.AssertExpectations(t)
}

func TestListAllBuckets(t *testing.T) {
	var ctx context.Context
	mockMinio := new(MockMinioClient)

	mockMinio.On("ListBuckets", mock.Anything).Return([]minio.BucketInfo{}, nil)

	_, err := mockMinio.ListBuckets(ctx)
	assert.NoError(t, err)

	mockMinio.AssertExpectations(t)
}

func TestListAllObjects(t *testing.T) {
	var ctx context.Context
	var opts minio.ListObjectsOptions
	mockMinio := new(MockMinioClient)

	mockMinio.On("ListObjects", mock.Anything, "test-bucket", mock.Anything).Return(make(chan minio.ObjectInfo))

	ch := mockMinio.ListObjects(ctx, "test-bucket", opts)
	assert.NotNil(t, ch)

	mockMinio.AssertExpectations(t)
}

func TestRemoveObject(t *testing.T) {
	var ctx context.Context
	var opts minio.RemoveObjectOptions
	mockMinio := new(MockMinioClient)

	mockMinio.On("RemoveObject", mock.Anything, "test-bucket", "test-object", mock.Anything).Return(nil)

	err := mockMinio.RemoveObject(ctx, "test-bucket", "test-object", opts)
	assert.NoError(t, err)

	mockMinio.AssertExpectations(t)
}

func TestRemoveBucket(t *testing.T) {
	var ctx context.Context
	mockMinio := new(MockMinioClient)

	mockMinio.On("RemoveBucket", mock.Anything, "test-bucket").Return(nil)

	err := mockMinio.RemoveBucket(ctx, "test-bucket")
	assert.NoError(t, err)

	mockMinio.AssertExpectations(t)
}
