package mqttBroker

import (
	"errors"
	"fmt"
	"os"
	"sync"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-golang-app-template/cmd/apptemplate/customLogger"
	MQTT "github.com/eclipse/paho.mqtt.golang"
)

var gMqttClientBuffer = New() // Mqtt clients buffer
var DefaultMqttServer = "127.0.0.1:1883"

// Get the custom logger to record logs (singleton instance): JSON Logger by default
var customLog = LOG.GetCustomSlogger(os.Stdout)

// //////////////////////////////////////////////////////////////////////
//
//	Implementation of mqtt wrapper supporting multiple mqtt clients
//
// //////////////////////////////////////////////////////////////////////
type MultipleMqttBroker struct{}

func (s *MultipleMqttBroker) Connect(clientID, serverAddr string) (err error) {
	return s.ConnectWithCred(clientID, serverAddr, "", "")
}

func (s *MultipleMqttBroker) ConnectWithCred(clientID, serverAddr, username, password string) (err error) {
	if serverAddr == "" {
		serverAddr = DefaultMqttServer
		customLog.PrintLogf(LOG.InfoLevel, "MultiMqttBroker connect to %s", DefaultMqttServer)
	} else {
		customLog.PrintLogf(LOG.InfoLevel, "MultiMqttBroker connect to %s, username %s, pwd %s", serverAddr, username, password)
	}

	// Create a ClientOptions struct
	opts := MQTT.NewClientOptions().AddBroker(serverAddr)
	opts.SetClientID(clientID)
	opts.SetUsername(username)
	opts.SetPassword(password)
	opts.SetAutoReconnect(true)

	// Create connection lost handler
	opts.OnConnectionLost = func(client MQTT.Client, err error) {
		customLog.PrintLogf(LOG.ErrLevel, "MultiMqttBroker connection lost %s for %s", serverAddr, clientID)
		gMqttClientBuffer.setIsConnectedWithLock(clientID, false)
	}

	// Create OnConnect function
	opts.OnConnect = func(client MQTT.Client) {
		customLog.PrintLogf(LOG.InfoLevel, "MultiMqttBroker connected %s for %s", serverAddr, clientID)
		gMqttClientBuffer.setIsConnectedWithLock(clientID, true)
	}

	// Create and start a client
	clientHandler := MQTT.NewClient(opts)
	if token := clientHandler.Connect(); token.Wait() && token.Error() != nil {
		return errors.New(fmt.Sprintln(token.Error()))
	}

	// Add new client handler into the buffer (key access is clientID)
	gMqttClientBuffer.setClientWithLock(clientID, clientHandler)

	return nil
}

func (s *MultipleMqttBroker) Subscribe(clientID, topic string, cbfunc func(m []byte, t string)) (err error) {
	// Get client handler
	clientHandler := gMqttClientBuffer.getClientWithLock(clientID)
	if clientHandler == nil {
		customLog.PrintLogf(LOG.WarnLevel, "MultiMqttBroker Subscribe client %s does not exist", clientID)
		return fmt.Errorf("Subscribe -> Requested client does not exist: %s", clientID)
	}

	// Subscribe to the topic
	token := clientHandler.Subscribe(topic, 0, func(client MQTT.Client, msg MQTT.Message) {
		cbfunc(msg.Payload(), msg.Topic())
	})
	if token.Wait() && token.Error() != nil {
		return errors.New(fmt.Sprintln(token.Error()))
	}
	return nil
}

func (s *MultipleMqttBroker) Unsubscribe(clientID, topic string) (err error) {
	// Get client handler
	clientHandler := gMqttClientBuffer.getClientWithLock(clientID)
	if clientHandler == nil {
		customLog.PrintLogf(LOG.WarnLevel, "MultiMqttBroker Unsubscribe client %s does not exist", clientID)
		return fmt.Errorf("Unsubscribe -> Requested client does not exist: %s", clientID)
	}

	// Unsubscribe from topic
	if token := clientHandler.Unsubscribe(topic); token.Wait() && token.Error() != nil {
		return errors.New(fmt.Sprintln(token.Error()))
	}
	return nil
}

func (s *MultipleMqttBroker) Publish(clientID, topic, text string) (err error) {
	// Get client handler
	clientHandler := gMqttClientBuffer.getClientWithLock(clientID)
	if clientHandler == nil {
		customLog.PrintLogf(LOG.WarnLevel, "MultiMqttBroker Publish client %s does not exist", clientID)
		return fmt.Errorf("Publish -> Requested client does not exist: %s", clientID)
	}

	// Publish the message
	if token := clientHandler.Publish(topic, 0, false, text); token.Wait() && token.Error() != nil {
		customLog.PrintLogf(LOG.ErrLevel, "MultiMqttBroker Publish error: %v", token.Error())
		return errors.New(fmt.Sprintln(token.Error()))
	}
	return nil
}

func (s *MultipleMqttBroker) Disconnect(clientID string) {
	// Get client handler
	clientHandler := gMqttClientBuffer.getClientWithLock(clientID)
	if clientHandler == nil {
		customLog.PrintLogf(LOG.WarnLevel, "MultiMqttBroker Disconnect client %s does not exist", clientID)
	} else {
		clientHandler.Disconnect(250)
		// Delete client
		gMqttClientBuffer.deleteClientWithLock(clientID)
	}
}

func (s *MultipleMqttBroker) IsConnectionOpen(clientID string) bool {
	// Get client handler
	clientHandler := gMqttClientBuffer.getClientWithLock(clientID)
	if clientHandler == nil {
		customLog.PrintLogf(LOG.WarnLevel, "MultiMqttBroker IsConnectionOpen client %s does not exist", clientID)
		return false
	}

	return clientHandler.IsConnectionOpen()
}

func (s *MultipleMqttBroker) GetConnectionStatus(clientID string) (bool, error) {
	// Get client handler
	clientHandler := gMqttClientBuffer.getClientWithLock(clientID)
	if clientHandler == nil {
		customLog.PrintLogf(LOG.WarnLevel, "MultiMqttBroker GetConnectionStatus client %s does not exist", clientID)
		return false, fmt.Errorf("GetConnectionStatus -> Requested client does not exist")
	}

	return gMqttClientBuffer.getIsConnectedWithLock(clientID), nil
}

// TO DO !!!!
func checkMultiMqttBrokerConn() bool {
	retValue := true

	// Iterate over all elements of clients map

	return retValue
}

////////////////////////////////////////////////////////////////////////
// 	Implementation of APIs to manage several mqtt clients
////////////////////////////////////////////////////////////////////////

type mqttClient struct {
	mutexClient sync.Mutex
	clients     map[string]MQTT.Client
	isConnected map[string]bool
}

func New() *mqttClient {
	return &mqttClient{
		clients:     make(map[string]MQTT.Client),
		isConnected: make(map[string]bool),
	}
}

func (cl *mqttClient) setClient(key string, client_handler MQTT.Client) {
	cl.clients[key] = client_handler
}

func (cl *mqttClient) getClient(key string) MQTT.Client {
	value, ok := cl.clients[key]
	if ok {
		return value
	}
	return nil
}

func (cl *mqttClient) setIsConnected(key string, status bool) {
	cl.isConnected[key] = status
}

func (cl *mqttClient) getIsConnected(key string) bool {
	value, ok := cl.isConnected[key]
	if ok {
		return value
	}
	return false
}

func (cl *mqttClient) deleteClient(key string) {
	delete(cl.clients, key)
	delete(cl.isConnected, key)
}

func (cl *mqttClient) setClientWithLock(key string, client_handler MQTT.Client) {
	cl.mutexClient.Lock()
	defer cl.mutexClient.Unlock()
	cl.setClient(key, client_handler)
}

func (cl *mqttClient) getClientWithLock(key string) MQTT.Client {
	cl.mutexClient.Lock()
	defer cl.mutexClient.Unlock()
	return cl.getClient(key)
}

func (cl *mqttClient) setIsConnectedWithLock(key string, status bool) {
	cl.mutexClient.Lock()
	defer cl.mutexClient.Unlock()
	cl.setIsConnected(key, status)
}

func (cl *mqttClient) getIsConnectedWithLock(key string) bool {
	cl.mutexClient.Lock()
	defer cl.mutexClient.Unlock()
	return cl.getIsConnected(key)
}

func (cl *mqttClient) deleteClientWithLock(key string) {
	cl.mutexClient.Lock()
	defer cl.mutexClient.Unlock()
	cl.deleteClient(key)
}
