package sqlca

import (
	"crypto/tls"
	"time"

	"github.com/civet148/log/v2"
	"github.com/civet148/redigo"
)

type RedisConfig struct {
	Address     string         // redis address, eg. "127.0.0.1:6379"
	Password    string         // redis password, default empty
	DB          int            // db index, default 0
	MaxActive   int            // max active connections
	MaxIdle     int            // max idle connections
	ConnTimeout *time.Duration // connection timeout

	// Close connections older than this duration. If the value is zero, then
	// the pool does not close connections based on age.
	MaxConnLifetime time.Duration
	ClientName      string
	UseTLS          bool
	SkipVerify      bool
	TlsConfig       *tls.Config
	SentinelConfig  *redigo.SentinelConfig
}
type SentinelConfig struct {
	MasterName       string // 哨兵模式必填
	SentinelPassword string // 哨兵认证密码
}

type dialOption struct {
	Debug         bool         //enable debug mode
	Max           int          //max active connections
	Idle          int          //max idle connections
	SSH           *SSH         //ssh tunnel server config
	DisableOffset bool         //disable page offset for LIMIT (default page no is 1, if true then page no start from 0)
	DefaultLimit  int32        //limit default (0 means no limit)
	RedisConfig   *RedisConfig //redis config
	AutoMigrate   bool         //auto migrate database schema
	Replicas      []string     //read only replica addresses, eg. "127.0.0.1:3307"
}

type Option func(*dialOption)

var defaultDialOption = &dialOption{
	Max:  DefaultConnMax,
	Idle: DefaultConnIdle,
}

func parseDialOption(opts ...Option) *dialOption {
	dialOpts := *defaultDialOption
	for _, opt := range opts {
		opt(&dialOpts)
	}
	log.Json(&dialOpts)
	return &dialOpts
}

func WithDebug() Option {
	return func(opt *dialOption) {
		opt.Debug = true
	}
}

func WithMaxConn(max int) Option {
	return func(opt *dialOption) {
		opt.Max = max
	}
}

func WithIdleConn(idle int) Option {
	return func(opt *dialOption) {
		opt.Idle = idle
	}
}

func WithDisableOffset() Option {
	return func(opt *dialOption) {
		opt.DisableOffset = true
	}
}

func WithDefaultLimit(limit int32) Option {
	return func(opt *dialOption) {
		opt.DefaultLimit = limit
	}
}

func WithSSH(ssh *SSH) Option {
	return func(opt *dialOption) {
		opt.SSH = ssh
	}
}

func WithRedisConfig(rc *RedisConfig) Option {
	return func(opt *dialOption) {
		opt.RedisConfig = rc
	}
}

func WithAutoMigrate() Option {
	return func(opt *dialOption) {
		opt.AutoMigrate = true
	}
}

// WithReplicas adds read only replica connection addresses.
// Each address can be a full database URL (eg. "mysql://root:123456@127.0.0.1:3306/test?charset=utf8mb4")
// which is parsed independently and may use a different account/password from master,
// or host:port only (eg. "127.0.0.1:3307") which inherits connection settings from master.
func WithReplicas(replicaAddrs ...string) Option {
	return func(opt *dialOption) {
		opt.Replicas = append(opt.Replicas, replicaAddrs...)
	}
}

/*-------------------------------------------------------------------------------*/

type lrvOptions struct {
	LeftColumn  string
	RightColumn string
}

type ShiftOption func(*lrvOptions)

func WithLeftCol(leftColumn string) ShiftOption {
	return func(opt *lrvOptions) {
		opt.LeftColumn = leftColumn
	}
}
func WithRightCol(rightColumn string) ShiftOption {
	return func(opt *lrvOptions) {
		opt.RightColumn = rightColumn
	}
}
