package redisClient

import (
	"fmt"
	"os"

	//"encoding/json"
	"time"

	"github.com/go-redis/redis"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/customLogger"
)

type PubsubStruct struct {
	channelName string
	pubsuber    *redis.PubSub
}

var redisClient *redis.Client
var AppListKeyName = "RunningApps"
var DefaultRedisServer = "127.0.0.1:6379"

// Get the custom logger to record logs (singleton instance): JSON Logger by default
var customLog = LOG.GetCustomSlogger(os.Stdout)

func InitRedisClient(redisServerAddr string) {
	if redisServerAddr == "" {
		redisServerAddr = DefaultRedisServer
	}

	redisClient = redis.NewClient(&redis.Options{
		Addr:     redisServerAddr,
		Password: "", // no password set
		DB:       0,  // use default DB
	})
}

func CloseRedisClient() {
	if redisClient != nil {
		if err := redisClient.Close(); err != nil {
		}
	}
}

func RedisPingTest() (string, error) {
	if redisClient != nil {
		return redisClient.Ping().Result()
	} else {
		return "", fmt.Errorf("no Redis client found")
	}
}

func RedisClientTest() {
	err := redisClient.Set("key", "value", 0).Err()
	if err != nil {
		panic(err)
	}

	val, err := redisClient.Get("key").Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("key", val)

	val2, err := redisClient.Get("key2").Result()

	if err == redis.Nil {
		fmt.Println("key2 does not exist")
	} else if err != nil {
		panic(err)
	} else {
		fmt.Println("key2", val2)
	}
}

// APIs for key/value
func GetAllKeys() ([]interface{}, error) {
	val, err := redisClient.Do("KEYS", "*").Result()

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Get KEYS * failed: %v", err)
		//       return "", err
	}
	return val.([]interface{}), nil
}

// APIs for application registry
func IsRunningAppsListExists() bool {
	var ret bool

	if redisClient == nil {
		customLog.PrintLogMsg(LOG.ErrLevel, "No Redis client found")
		return ret
	}

	val, err := redisClient.HLen(AppListKeyName).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "HLen key %s failed:%v", AppListKeyName, err)
	} else {
		if val != 0 {
			ret = true
		}
	}
	return ret
}

func IsAppValueExists(field string) bool {

	if redisClient == nil {
		customLog.PrintLogMsg(LOG.ErrLevel, "No Redis client found")
		return false
	}

	ret, err := redisClient.HExists(AppListKeyName, field).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "HExists key %s, field %s, failed:%v", AppListKeyName, field, err)
	} else {
		return ret
	}
	return ret
}

func GetAppValue(field string) (string, error) {

	if redisClient == nil {
		return "", fmt.Errorf("no Redis client found")
	}

	val, err := redisClient.HGet(AppListKeyName, field).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "HGet key %s field %s failed:%v", AppListKeyName, field, err)
		return "", err
	}
	return val, nil
}

func SetAppValue(field, value string) (bool, error) {

	if redisClient == nil {
		return false, fmt.Errorf("no Redis client found")
	}

	_, err := redisClient.HSet(AppListKeyName, field, value).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "HSet key %s field %s value %s failed:%v", AppListKeyName, field, value, err)
		return false, err
	} else {
		return true, nil
	}
}

func GetRunningAppsList() (map[string]string, error) {

	if redisClient == nil {
		return nil, fmt.Errorf("no Redis client found")
	}

	appList, err := redisClient.HGetAll(AppListKeyName).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "HGetAll key %s failed:%v", AppListKeyName, err)
		return nil, err
	}
	return appList, nil

}

func IsAppEntryExists(hash, field string) bool {

	if redisClient == nil {
		customLog.PrintLogMsg(LOG.ErrLevel, "No Redis client found")
		return false
	}

	ret, err := redisClient.HExists(hash, field).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "HExists key %s, field %s, failed:%v", hash, field, err)
	} else {
		return ret
	}
	return ret
}

func GetAppEntry(appName string) (map[string]string, error) {

	if redisClient == nil {
		return nil, fmt.Errorf("no Redis client found")
	}

	appEntry, err := redisClient.HGetAll(appName).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "HGetAll key %s failed:%v", appName, err)
		return nil, err
	}
	return appEntry, nil
}

func SetAppEntry(hash string, fields, values []string) (bool, error) {

	if redisClient == nil {
		return false, fmt.Errorf("no Redis client found")
	}

	for i := 0; i < len(fields); i++ {
		_, err := redisClient.HSet(hash, fields[i], values[i]).Result()
		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "HSet key %s field %s value %s failed:%v", AppListKeyName, fields[i], values[i], err)
			return false, err
		}
	}
	return true, nil
}

func DelOneKey(appName string) (err error) {
	if redisClient != nil {
		return fmt.Errorf("no Redis client found")
	}

	err = redisClient.Del(appName).Err()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Del key %s failed:%v", appName, err)
		return err
	}
	return nil
}

func HdelKeyField(key string, field string) (err error) {
	if redisClient != nil {
		return fmt.Errorf("no Redis client found")
	}

	err = redisClient.HDel(key, field).Err()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "HDel key %s field %s failed:%v", key, field, err)
		return err
	}
	return nil
}

// APIs for publish/subscribe
func SendMessage(channel string, message string) (err error) {
	err = redisClient.Publish(channel, message).Err()

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Publish channel %s message %s failed:%v", channel, message, err)
		return err
	}
	return nil
}

func ReceiveMessage(channel string) (retMsg string, err error) {

	pubsub := redisClient.Subscribe(channel)

	msg, err := pubsub.ReceiveMessage()
	if err != nil {
		panic(err)
	}
	customLog.PrintLogf(LOG.InfoLevel, "ReceiveMessage channel %s payload %s ", msg.Channel, msg.Payload)

	return msg.Payload, nil
}

func ReceiveCbMessage(channel string, callback func(message []byte)) (retMsg string, err error) {

	go func() {
		pubsub := redisClient.Subscribe(channel)

		for {

			msg, err := pubsub.ReceiveMessage()
			if err != nil {
				panic(err)
			}

			callback([]byte(msg.Payload))

		}
	}()

	return "", nil
}

func StopRecvMessage(channel string) (err error) {

	//    var pubsub = pubsubList[channel].pubsuber
	pubsub := redisClient.Subscribe(channel)

	err = pubsub.Unsubscribe(channel)

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Unsubscribe channel %s failed:%v", channel, err)
		return err
	}
	return nil
}

// APIs for psublish/pattern subscribe
func ReceiveEvent(patterns string) (err error) {
	pubsub := redisClient.PSubscribe(patterns)

	_, err = pubsub.ReceiveTimeout(0)

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "ReceiveEvent patterns %s failed:%v", patterns, err)
		return err
	}
	return nil
}

func ReceiveCbEvent(patterns string, callback func(message []byte)) (err error) {
	pubsub := redisClient.PSubscribe(patterns)

	_, err = pubsub.ReceiveTimeout(0)

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "ReceiveCbEvent patterns %s failed:%v", patterns, err)
		return err
	}
	return nil
}

// APIs for streams
func StreamsXadd(stream, id, key, value string) (err error) {
	_, err = redisClient.XAdd(&redis.XAddArgs{
		Stream: stream,
		ID:     id,
		Values: map[string]interface{}{key: value},
	}).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "StreamsXadd stream %s failed:%v", stream, err)
		return err
	}
	return nil
}

func StreamsXaddN(stream, id, key, value string, maxLen, maxLenApprox int64) (err error) {
	_, err = redisClient.XAdd(&redis.XAddArgs{
		Stream:       stream,
		ID:           id,
		MaxLen:       maxLen,
		MaxLenApprox: maxLenApprox,
		Values:       map[string]interface{}{key: value},
	}).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "StreamsXaddN stream %s failed:%v", stream, err)
		return err
	}
	return nil
}

func StreamsXaddAll(stream, id string, value map[string]interface{}) (err error) {
	_, err = redisClient.XAdd(&redis.XAddArgs{
		Stream: stream,
		ID:     id,
		Values: value,
	}).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "StreamsXaddAll stream %s failed:%v", stream, err)
		return err
	}
	return nil
}

func StreamsXaddAllN(stream, id string, value map[string]interface{}, maxLen, maxLenApprox int64) (err error) {
	_, err = redisClient.XAdd(&redis.XAddArgs{
		Stream:       stream,
		ID:           id,
		MaxLen:       maxLen,
		MaxLenApprox: maxLenApprox,
		Values:       value,
	}).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "StreamsXaddAllN stream %s failed:%v", stream, err)
		return err
	}
	return nil
}

func StreamsXread(stream string, timeout time.Duration) (res []redis.XStream, err error) {
	res, err = redisClient.XRead(&redis.XReadArgs{
		Streams: []string{stream, "$"},
		Count:   1,
		Block:   timeout * time.Millisecond,
	}).Result()

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "StreamsXread stream %s failed:%v", stream, err)
		return nil, err
	}
	return res, nil
}

func StreamsXrange(stream, startId, stopId string) (vals []redis.XMessage, err error) {
	vals, err = redisClient.XRange(stream, startId, stopId).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "StreamsXrange stream %s failed:%v", stream, err)
		return nil, err
	}
	return vals, nil
}

func StreamsXrangeN(stream, startId, stopId string, count int64) (vals []redis.XMessage, err error) {
	vals, err = redisClient.XRangeN(stream, startId, stopId, count).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "StreamsXrangeN stream %s failed:%v", stream, err)
		return nil, err
	}
	return vals, nil
}

func StreamsXrangeAll(stream string) (vals []redis.XMessage, err error) {
	vals, err = redisClient.XRange(stream, "-", "+").Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "StreamsXrangeAll stream %s failed:%v", stream, err)
		return nil, err
	}
	return vals, nil
}

// APIs for Redis Hash

// Add a hash key to a Redis hash
func AddHashKeyToRedis(key, field, val string) error {

	if redisClient != nil {
		_, err := redisClient.HSet(key, field, val).Result()
		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "AddHashKeyToRedis key %s, field %s, value %s, failed:%v", key, field, val, err)
			return err
		}
	} else {
		customLog.PrintLogMsg(LOG.ErrLevel, "No Redis client found")
	}
	return nil
}

// Load hash key field from Redis
func LoadHashFieldFromRedis(key, field string) (val string, err error) {

	if redisClient != nil {
		return "", fmt.Errorf("no Redis client found")
	}

	val, err = redisClient.HGet(key, field).Result()
	if err != nil {
		return "", err
	}
	return val, err
}

// Load hash key from Redis
func LoadHashKeyFromRedis(key string) (map[string]string, error) {

	if redisClient == nil {
		return nil, fmt.Errorf("no Redis client found")
	}

	values, err := redisClient.HGetAll(key).Result()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "LoadHashKeyFromRedis key %s failed:%v", key, err)
		return nil, err // Return empty map
	}
	return values, nil
}
