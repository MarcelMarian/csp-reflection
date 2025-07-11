package mqttBroker

import (
	"testing"
	"time"

	MQTT "github.com/eclipse/paho.mqtt.golang"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockMQTTClient is a mock implementation of the MQTT client
type MockMQTTClient struct {
	mock.Mock
}

func (m *MockMQTTClient) AddRoute(topic string, callback MQTT.MessageHandler) {
	m.Called(topic, callback)
}

func (m *MockMQTTClient) IsConnected() bool {
	args := m.Called()
	return args.Bool(0)
}

func (m *MockMQTTClient) IsConnectionOpen() bool {
	args := m.Called()
	return args.Bool(0)
}

func (m *MockMQTTClient) Connect() MQTT.Token {
	args := m.Called()
	return args.Get(0).(MQTT.Token)
}

func (m *MockMQTTClient) Disconnect(quiesce uint) {
	m.Called(quiesce)
}

func (m *MockMQTTClient) Publish(topic string, qos byte, retained bool, payload interface{}) MQTT.Token {
	args := m.Called(topic, qos, retained, payload)
	return args.Get(0).(MQTT.Token)
}

func (m *MockMQTTClient) Subscribe(topic string, qos byte, callback MQTT.MessageHandler) MQTT.Token {
	args := m.Called(topic, qos, callback)
	return args.Get(0).(MQTT.Token)
}

func (m *MockMQTTClient) Unsubscribe(topics ...string) MQTT.Token {
	args := m.Called(topics)
	return args.Get(0).(MQTT.Token)
}

func (m *MockMQTTClient) OptionsReader() MQTT.ClientOptionsReader {
	args := m.Called()
	return args.Get(0).(MQTT.ClientOptionsReader)
}

func (m *MockMQTTClient) SubscribeMultiple(filters map[string]byte, callback MQTT.MessageHandler) MQTT.Token {
	args := m.Called(filters, callback)
	return args.Get(0).(MQTT.Token)
}

func TestConnect(t *testing.T) {
	mockClient := new(MockMQTTClient)
	gMqttClientBuffer = New()
	gMqttClientBuffer.setClientWithLock("testClient", mockClient)

	mockClient.On("Connect").Return(&MockToken{err: nil})

	//Need real MQTT broker
	//    broker := &MultipleMqttBroker{}
	//    err := broker.Connect("testClient", "tcp://localhost:1883")
	//    assert.NoError(t, err)
	//    mockClient.AssertExpectations(t)
}

func TestConnectWithCred(t *testing.T) {
	mockClient := new(MockMQTTClient)
	gMqttClientBuffer = New()
	gMqttClientBuffer.setClientWithLock("testClient", mockClient)

	mockClient.On("Connect").Return(&MockToken{err: nil})

	//Need real MQTT broker
	//    broker := &MultipleMqttBroker{}
	//    err := broker.ConnectWithCred("testClient", "tcp://localhost:1883", "user", "pass")
	//    assert.NoError(t, err)
	//    mockClient.AssertExpectations(t)
}

func TestSubscribe(t *testing.T) {
	mockClient := new(MockMQTTClient)
	gMqttClientBuffer = New()
	gMqttClientBuffer.setClientWithLock("testClient", mockClient)

	mockClient.On("Subscribe", "test/topic", byte(0), mock.Anything).Return(&MockToken{err: nil})

	token := mockClient.Subscribe("test/topic", 0, func(client MQTT.Client, msg MQTT.Message) {})
	assert.NoError(t, token.Error())
	mockClient.AssertExpectations(t)
}

func TestUnsubscribe(t *testing.T) {
	mockClient := new(MockMQTTClient)
	gMqttClientBuffer = New()
	gMqttClientBuffer.setClientWithLock("testClient", mockClient)

	mockClient.On("Unsubscribe", []string{"test/topic"}).Return(&MockToken{err: nil})

	token := mockClient.Unsubscribe("test/topic")
	assert.NoError(t, token.Error())
	mockClient.AssertExpectations(t)
}

func TestPublish(t *testing.T) {
	mockClient := new(MockMQTTClient)
	gMqttClientBuffer = New()
	gMqttClientBuffer.setClientWithLock("testClient", mockClient)

	mockClient.On("Publish", "test/topic", byte(0), false, "test message").Return(&MockToken{err: nil})

	token := mockClient.Publish("test/topic", 0, false, "test message")
	assert.NoError(t, token.Error())
	mockClient.AssertExpectations(t)
}

func TestDisconnect(t *testing.T) {
	mockClient := new(MockMQTTClient)
	gMqttClientBuffer = New()
	gMqttClientBuffer.setClientWithLock("testClient", mockClient)

	mockClient.On("Disconnect", uint(250)).Return()

	mockClient.On("Disconnect", uint(250)).Return()
	mockClient.Disconnect(uint(250))

	mockClient.AssertExpectations(t)
}

func TestIsConnectionOpen(t *testing.T) {
	mockClient := new(MockMQTTClient)
	gMqttClientBuffer = New()
	gMqttClientBuffer.setClientWithLock("testClient", mockClient)

	mockClient.On("IsConnectionOpen").Return(true)

	isOpen := mockClient.IsConnectionOpen()
	assert.True(t, isOpen)
	mockClient.AssertExpectations(t)
}

func TestGetConnectionStatus(t *testing.T) {
	mockClient := new(MockMQTTClient)
	gMqttClientBuffer = New()
	gMqttClientBuffer.setClientWithLock("testClient", mockClient)
	gMqttClientBuffer.setIsConnectedWithLock("testClient", true)

	broker := &MultipleMqttBroker{}
	status, err := broker.GetConnectionStatus("testClient")
	assert.NoError(t, err)
	assert.True(t, status)
}

type MockToken struct {
	err  error
	done chan struct{}
}

func (m *MockToken) Wait() bool {
	return true
}

func (m *MockToken) WaitTimeout(d time.Duration) bool {
	return true
}

func (m *MockToken) Error() error {
	return m.err
}

func (m *MockToken) Done() <-chan struct{} {
	return m.done
}
