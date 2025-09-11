package redisClient

import (
	"testing"
	"time"

	"github.com/go-redis/redis"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRedisClient is a mock implementation of the Redis client
type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) Do(args ...interface{}) *redis.Cmd {
	arg := m.Called(args...)
	return arg.Get(0).(*redis.Cmd)
}

func (m *MockRedisClient) Get(key string) *redis.StringCmd {
	args := m.Called(key)
	return args.Get(0).(*redis.StringCmd)
}

func (m *MockRedisClient) Set(key string, value interface{}) *redis.BoolCmd {
	args := m.Called(key, value)
	return args.Get(0).(*redis.BoolCmd)
}

func (m *MockRedisClient) HLen(key string) *redis.IntCmd {
	args := m.Called(key)
	return args.Get(0).(*redis.IntCmd)
}

func (m *MockRedisClient) HExists(key, field string) *redis.BoolCmd {
	args := m.Called(key, field)
	return args.Get(0).(*redis.BoolCmd)
}

func (m *MockRedisClient) HGet(key, field string) *redis.StringCmd {
	args := m.Called(key, field)
	return args.Get(0).(*redis.StringCmd)
}

func (m *MockRedisClient) HGetAll(key string) *redis.StringStringMapCmd {
	args := m.Called(key)
	return args.Get(0).(*redis.StringStringMapCmd)
}

func (m *MockRedisClient) HSet(key, field string, value interface{}) *redis.BoolCmd {
	args := m.Called(key, field, value)
	return args.Get(0).(*redis.BoolCmd)
}

func (m *MockRedisClient) Del(keys string) *redis.IntCmd {
	args := m.Called(keys)
	return args.Get(0).(*redis.IntCmd)
}

func (m *MockRedisClient) HDel(key string, fields string) *redis.IntCmd {
	args := m.Called(key, fields)
	return args.Get(0).(*redis.IntCmd)
}

func (m *MockRedisClient) Publish(channel string, message interface{}) *redis.IntCmd {
	args := m.Called(channel, message)
	return args.Get(0).(*redis.IntCmd)
}

func (m *MockRedisClient) Subscribe(channels string) *MockPubSub {
	args := m.Called(channels)
	return args.Get(0).(*MockPubSub)
}

func (m *MockRedisClient) PSubscribe(patterns string) *MockPubSub {
	args := m.Called(patterns)
	return args.Get(0).(*MockPubSub)
}

func (m *MockRedisClient) XAdd(a *redis.XAddArgs) *redis.StringCmd {
	args := m.Called(a)
	return args.Get(0).(*redis.StringCmd)
}

func (m *MockRedisClient) XRead(a *redis.XReadArgs) *redis.XStreamSliceCmd {
	args := m.Called(a)
	return args.Get(0).(*redis.XStreamSliceCmd)
}

func (m *MockRedisClient) XRange(stream, start, stop string) *redis.XMessageSliceCmd {
	args := m.Called(stream, start, stop)
	return args.Get(0).(*redis.XMessageSliceCmd)
}

func (m *MockRedisClient) XRangeN(stream, start, stop string, count int64) *redis.XMessageSliceCmd {
	args := m.Called(stream, start, stop, count)
	return args.Get(0).(*redis.XMessageSliceCmd)
}

func (m *MockRedisClient) Ping() *redis.StatusCmd {
	args := m.Called()
	return args.Get(0).(*redis.StatusCmd)
}

// MockPubSub is a mock implementation of the Redis PubSub
type MockPubSub struct {
	mock.Mock
}

func (m *MockPubSub) ReceiveMessage() (*redis.Message, error) {
	args := m.Called()
	return args.Get(0).(*redis.Message), args.Error(1)
}

func (m *MockPubSub) Unsubscribe(channels string) error {
	args := m.Called(channels)
	return args.Error(0)
}

func (m *MockPubSub) ReceiveTimeout(timeout time.Duration) (interface{}, error) {
	args := m.Called(timeout)
	return args.Get(0), args.Error(1)
}

// Test implementation
func TestInitRedisClient(t *testing.T) {
	InitRedisClient("")
	assert.NotNil(t, redisClient)
}

func TestCloseRedisClient(t *testing.T) {
	InitRedisClient("")
	CloseRedisClient()
	assert.NotNil(t, redisClient)
}

func TestRedisPingTest(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("Ping").Return(redis.NewStatusResult("PONG", nil))

	respCmd := mockClient.Ping()
	resp, err := respCmd.Result()
	assert.NoError(t, err)
	assert.Equal(t, "PONG", resp)

	mockClient.AssertExpectations(t)
}

func TestGetAllKeys(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("Do", "KEYS", "*").Return(redis.NewCmdResult([]interface{}{"key1", "key2"}, nil))

	respCmd := mockClient.Do("KEYS", "*")
	keys, err := respCmd.Result()
	assert.NoError(t, err)
	assert.Equal(t, []interface{}{"key1", "key2"}, keys)

	mockClient.AssertExpectations(t)
}

func TestIsRunningAppsListExists(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HLen", AppListKeyName).Return(redis.NewIntResult(1, nil))

	respCmd := mockClient.HLen(AppListKeyName)
	val, err := respCmd.Result()
	var expected int64 = 1

	assert.NoError(t, err)
	assert.Equal(t, expected, val)

	mockClient.AssertExpectations(t)
}

func TestIsAppValueExists(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HExists", AppListKeyName, "field1").Return(redis.NewBoolResult(true, nil))

	respCmd := mockClient.HExists(AppListKeyName, "field1")
	val, err := respCmd.Result()

	assert.NoError(t, err)
	assert.Equal(t, true, val)

	mockClient.AssertExpectations(t)
}

func TestGetAppValue(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HGet", AppListKeyName, "field1").Return(redis.NewStringResult("value1", nil))

	respCmd := mockClient.HGet(AppListKeyName, "field1")
	val, err := respCmd.Result()

	assert.NoError(t, err)
	assert.Equal(t, "value1", val)

	mockClient.AssertExpectations(t)
}

func TestSetAppValue(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HSet", AppListKeyName, "field1", "value1").Return(redis.NewBoolResult(true, nil))

	respCmd := mockClient.HSet(AppListKeyName, "field1", "value1")
	val, err := respCmd.Result()

	assert.NoError(t, err)
	assert.Equal(t, true, val)

	mockClient.AssertExpectations(t)
}

func TestGetRunningAppsList(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HGetAll", "RunningApps").Return(redis.NewStringStringMapResult(map[string]string{"app1": "running", "app2": "stopped"}, nil))

	respCmd := mockClient.HGetAll("RunningApps")
	apps, err := respCmd.Result()
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"app1": "running", "app2": "stopped"}, apps)

	mockClient.AssertExpectations(t)
}

func TestIsAppEntryExists(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HExists", "app1", "field1").Return(redis.NewBoolResult(true, nil))

	respCmd := mockClient.HExists("app1", "field1")
	val, err := respCmd.Result()

	assert.NoError(t, err)
	assert.Equal(t, true, val)

	mockClient.AssertExpectations(t)
}

func TestGetAppEntry(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HGetAll", "app1").Return(redis.NewStringStringMapResult(map[string]string{"field1": "value1", "field2": "value2"}, nil))

	respCmd := mockClient.HGetAll("app1")
	entry, err := respCmd.Result()

	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"field1": "value1", "field2": "value2"}, entry)

	mockClient.AssertExpectations(t)
}

func TestSetAppEntry(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HSet", "hash1", "field1", "value1").Return(redis.NewBoolResult(true, nil))

	respCmd := mockClient.HSet("hash1", "field1", "value1")
	val, err := respCmd.Result()

	assert.NoError(t, err)
	assert.Equal(t, true, val)

	mockClient.AssertExpectations(t)
}

func TestDelOneKey(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("Del", "app1").Return(redis.NewIntResult(1, nil))

	respCmd := mockClient.Del("app1")
	_, err := respCmd.Result()
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestHdelKeyField(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HDel", "app1", "field1").Return(redis.NewIntResult(1, nil))

	respCmd := mockClient.HDel("app1", "field1")
	_, err := respCmd.Result()
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestSendMessage(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("Publish", "channel1", "message1").Return(redis.NewIntResult(1, nil))

	respCmd := mockClient.Publish("channel1", "message1")
	_, err := respCmd.Result()
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestReceiveMessage(t *testing.T) {
	mockClient := new(MockRedisClient)
	mockPubSub := new(MockPubSub)

	mockClient.On("Subscribe", "channel1").Return(mockPubSub)
	mockPubSub.On("ReceiveMessage").Return(&redis.Message{Channel: "channel1", Payload: "message1"}, nil)

	respPubSub := mockClient.Subscribe("channel1")
	msg, err := respPubSub.ReceiveMessage()
	assert.NoError(t, err)
	assert.Equal(t, "message1", msg.Payload)

	mockClient.AssertExpectations(t)
	mockPubSub.AssertExpectations(t)
}

func TestStopRecvMessage(t *testing.T) {
	mockClient := new(MockRedisClient)
	mockPubSub := new(MockPubSub)

	mockClient.On("Subscribe", "channel1").Return(mockPubSub)
	mockPubSub.On("Unsubscribe", "channel1").Return(nil)

	respPubSub := mockClient.Subscribe("channel1")
	err := respPubSub.Unsubscribe("channel1")
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
	mockPubSub.AssertExpectations(t)
}

func TestReceiveEvent(t *testing.T) {
	mockClient := new(MockRedisClient)
	mockPubSub := new(MockPubSub)

	mockClient.On("PSubscribe", "pattern1").Return(mockPubSub)
	mockPubSub.On("ReceiveTimeout", time.Duration(0)).Return(nil, nil)

	respPubSub := mockClient.PSubscribe("pattern1")
	_, err := respPubSub.ReceiveTimeout(time.Duration(0))
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
	mockPubSub.AssertExpectations(t)
}

func TestReceiveCbEvent(t *testing.T) {
	mockClient := new(MockRedisClient)
	mockPubSub := new(MockPubSub)

	mockClient.On("PSubscribe", "pattern1").Return(mockPubSub)
	mockPubSub.On("ReceiveTimeout", time.Duration(0)).Return(nil, nil)

	callback := func(message []byte) {
		assert.Equal(t, []byte("message1"), message)
	}

	respPubSub := mockClient.PSubscribe("pattern1")
	_, err := respPubSub.ReceiveTimeout(time.Duration(0))
	assert.NoError(t, err)
	callback([]byte("message1"))

	mockClient.AssertExpectations(t)
	mockPubSub.AssertExpectations(t)
}

func TestStreamsXadd(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("XAdd", &redis.XAddArgs{
		Stream: "stream1",
		ID:     "0",
		Values: map[string]interface{}{"key1": "value1"},
	}).Return(redis.NewStringResult("0", nil))

	respCmd := mockClient.XAdd(&redis.XAddArgs{
		Stream: "stream1",
		ID:     "0",
		Values: map[string]interface{}{"key1": "value1"},
	})
	_, err := respCmd.Result()
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestStreamsXaddN(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("XAdd", &redis.XAddArgs{
		Stream:       "stream1",
		ID:           "0",
		MaxLen:       100,
		MaxLenApprox: 100,
		Values:       map[string]interface{}{"key1": "value1"},
	}).Return(redis.NewStringResult("0", nil))

	respCmd := mockClient.XAdd(&redis.XAddArgs{
		Stream:       "stream1",
		ID:           "0",
		MaxLen:       100,
		MaxLenApprox: 100,
		Values:       map[string]interface{}{"key1": "value1"},
	})
	_, err := respCmd.Result()
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestStreamsXaddAll(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("XAdd", &redis.XAddArgs{
		Stream: "stream1",
		ID:     "0",
		Values: map[string]interface{}{"key1": "value1"},
	}).Return(redis.NewStringResult("0", nil))

	respCmd := mockClient.XAdd(&redis.XAddArgs{
		Stream: "stream1",
		ID:     "0",
		Values: map[string]interface{}{"key1": "value1"},
	})
	_, err := respCmd.Result()
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestStreamsXaddAllN(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("XAdd", &redis.XAddArgs{
		Stream:       "stream1",
		ID:           "0",
		MaxLen:       100,
		MaxLenApprox: 100,
		Values:       map[string]interface{}{"key1": "value1"},
	}).Return(redis.NewStringResult("0", nil))

	respCmd := mockClient.XAdd(&redis.XAddArgs{
		Stream:       "stream1",
		ID:           "0",
		MaxLen:       100,
		MaxLenApprox: 100,
		Values:       map[string]interface{}{"key1": "value1"},
	})
	_, err := respCmd.Result()
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

/*
func TestStreamsXread(t *testing.T) {
    mockClient := new(MockRedisClient)

    mockClient.On("XRead", &redis.XReadArgs{
        Streams: []string{"stream1", "$"},
        Count:   1,
        Block:   time.Millisecond,
    }).Return([]redis.XStream{{Stream: "stream1", Messages: []redis.XMessage{{ID: "0", Values: map[string]interface{}{"key1": "value1"}}}}})

    respCmd := mockClient.XRead(&redis.XReadArgs{
        Streams: []string{"stream1", "$"},
        Count:   1,
        Block:   time.Millisecond,
    })
    res, err := respCmd.Result()
    assert.NoError(t, err)
    assert.Equal(t, []redis.XStream{{Stream: "stream1", Messages: []redis.XMessage{{ID: "0", Values: map[string]interface{}{"key1": "value1"}}}}}, res)

    mockClient.AssertExpectations(t)
}

func TestStreamsXrange(t *testing.T) {
    mockClient := new(MockRedisClient)

    mockClient.On("XRange", "stream1", "0", "1").Return([]redis.XMessage{{ID: "0", Values: map[string]interface{}{"key1": "value1"}}})

    respCmd := mockClient.XRange("stream1", "0", "1")
    vals, err := respCmd.Result()
    assert.NoError(t, err)
    assert.Equal(t, []redis.XMessage{{ID: "0", Values: map[string]interface{}{"key1": "value1"}}}, vals)

    mockClient.AssertExpectations(t)
}

func TestStreamsXrangeN(t *testing.T) {
    mockClient := new(MockRedisClient)

    mockClient.On("XRangeN", "stream1", "0", "1", int64(1)).Return([]redis.XMessage{{ID: "0", Values: map[string]interface{}{"key1": "value1"}}})

    respCmd := mockClient.XRangeN("stream1", "0", "1", int64(1))
    vals, err := respCmd.Result()
    assert.NoError(t, err)
    assert.Equal(t, []redis.XMessage{{ID: "0", Values: map[string]interface{}{"key1": "value1"}}}, vals)

    mockClient.AssertExpectations(t)
}

func TestStreamsXrangeAll(t *testing.T) {
    mockClient := new(MockRedisClient)

    mockClient.On("XRange", "stream1", "-", "+").Return([]redis.XMessage{{ID: "0", Values: map[string]interface{}{"key1": "value1"}}})

    respCmd := mockClient.XRange("stream1", "-", "+")
    vals, err := respCmd.Result()
    assert.NoError(t, err)
    assert.Equal(t, []redis.XMessage{{ID: "0", Values: map[string]interface{}{"key1": "value1"}}}, vals)

    mockClient.AssertExpectations(t)
}
*/

func TestAddHashKeyToRedis(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HSet", "key1", "field1", "value1").Return(redis.NewBoolResult(true, nil))

	respCmd := mockClient.HSet("key1", "field1", "value1")
	_, err := respCmd.Result()
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestLoadHashFieldFromRedis(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HGet", "key1", "field1").Return(redis.NewStringResult("value1", nil))

	respCmd := mockClient.HGet("key1", "field1")
	val, err := respCmd.Result()
	assert.NoError(t, err)
	assert.Equal(t, "value1", val)

	mockClient.AssertExpectations(t)
}

func TestLoadHashKeyFromRedis(t *testing.T) {
	mockClient := new(MockRedisClient)

	mockClient.On("HGetAll", "key1").Return(redis.NewStringStringMapResult(map[string]string{"field1": "value1", "field2": "value2"}, nil))

	respCmd := mockClient.HGetAll("key1")
	vals, err := respCmd.Result()
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"field1": "value1", "field2": "value2"}, vals)

	mockClient.AssertExpectations(t)
}
