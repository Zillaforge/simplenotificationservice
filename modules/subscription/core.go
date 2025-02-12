package consumer

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/msgqueue"
	"fmt"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

var SubPluginMap map[string]SubscriptionProvider = make(map[string]SubscriptionProvider)
var supportProtocols []string

type SubscriptionProvider interface {
	SubscriptionCheckProvider
	SetConfig(conf []byte)
	InitPlugin() bool
	Notify(*msgqueue.Context) error
}

type SubscriptionCheckProvider interface {
	GetKey() int
	GetName() string
	CheckEndpoint(string) (bool, error)
	RawMessageDeliverySupported() bool
}

func SetDefaultSub(subs ...SubscriptionProvider) {
	for _, s := range subs {
		SubPluginMap[s.GetName()] = s
	}
}

func GetSubKey(pName string) int {
	if s, ok := SubPluginMap[pName]; ok {
		return s.GetKey()
	}

	return -1
}

// InitSubscribeChecker 主要用於在Server Daemon上面，初始化Subscription
func InitSubscribeChecker(supports []string) {
	supportProtocols = supports
	var dropSubs []string
	for _, p := range SubPluginMap {
		if !isSupported(p.GetName()) {
			dropSubs = append(dropSubs, p.GetName())
		}
		zap.L().With(zap.Any(cnt.ModuleSubscription, "range SubPluginMap")).Info(fmt.Sprintf("init %s checker success", p.GetName()))
	}
	zap.L().With(zap.Any(cnt.ModuleSubscription, "dropSubs")).Warn(fmt.Sprintf("drop subscription checker%s", dropSubs))
	for _, drop := range dropSubs {
		delete(SubPluginMap, drop)
	}
}

// GetSubscribe 提供創建Subscribe時驗證用戶帶上來的Endpoint是否正確
func GetSubscribe(protocol string) SubscriptionCheckProvider {
	if sub, ok := SubPluginMap[protocol]; ok {
		return sub
	}
	return nil
}

func Init(supports []string, configurations interface{}) {

	supportProtocols = supports
	confMap := convert2Map(configurations)
	var dropSubs []string
	for _, p := range SubPluginMap {
		if !isSupported(p.GetName()) {
			dropSubs = append(dropSubs, p.GetName())
		}
		p.SetConfig(confMap[p.GetName()])
		if !p.InitPlugin() {
			continue
		}
		SubPluginMap[p.GetName()] = p
		zap.L().With(zap.Any(cnt.ModuleSubscription, "range SubPluginMap")).Info(fmt.Sprintf("init %s success", p.GetName()))
	}
	zap.L().With(zap.Any(cnt.ModuleSubscription, "dropSubs")).Warn(fmt.Sprintf("drop subscription %s", dropSubs))

	for _, drop := range dropSubs {
		delete(SubPluginMap, drop)
	}
}

func LoadEndRoutes(callback func(int, SubscriptionProvider)) {
	zap.L().With(zap.Any(cnt.ModuleSubscription, "LoadEndRoutes")).Info(fmt.Sprintf("Total number of subscription %d", len(SubPluginMap)))
	for k, v := range SubPluginMap {
		zap.L().With(zap.Any(cnt.ModuleSubscription, "range SubPluginMap")).Info(fmt.Sprintf("load subscription %s success", k))
		callback(v.GetKey(), v)
	}
}

func convert2Map(v interface{}) (m map[string][]byte) {
	m = make(map[string][]byte)
	confSlice, ok := v.([]interface{})
	if !ok {
		panic("subscription configration can't convert to []interface{}")
	}
	for _, c := range confSlice {
		cMap, ok := c.(map[string]interface{})
		if !ok {
			panic("configration element can't convert to map[interface{}]interface{}")
		}
		proto, ok := cMap["protocol"]
		if !ok {
			panic("need protocol parameter in configuration element")
		}
		protoStr, ok := proto.(string)
		if !ok {
			panic("value of protocol key need string type")
		}
		if !isSupported(protoStr) {
			continue
		}
		b, err := yaml.Marshal(cMap)
		if err != nil {
			panic("configuration element can't to yaml format")
		}
		m[protoStr] = b
	}
	if len(supportProtocols) != len(m) {
		panic("subscription's supports and configurations is not equal")
	}
	return
}

func isSupported(proto string) bool {
	for _, itm := range supportProtocols {
		if proto == itm {
			return true
		}
	}
	return false
}
