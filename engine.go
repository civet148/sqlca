package sqlca

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"strings"
	"time"

	_ "gitee.com/opengauss/openGauss-connector-go-pq" //open gauss golang driver of gitee.com
	"github.com/civet148/redigo"
	types2 "github.com/civet148/sqlca/v3/internal/types"
	"github.com/sony/sonyflake"
	"gorm.io/gorm/logger"
	//_ "github.com/denisenkom/go-mssqldb" //mssql golang driver
	"github.com/civet148/log/v2"
	"github.com/gansidui/geohash"
	_ "github.com/go-sql-driver/mysql" //mysql golang driver
	"github.com/jmoiron/sqlx"          //sqlx package
	_ "github.com/lib/pq"              //postgres golang driver
	_ "github.com/mattn/go-sqlite3"    //sqlite3 golang driver
	"gorm.io/gorm"
)

const (
	DefaultConnMax  = 150
	DefaultConnIdle = 5
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type ID uint64

func (id ID) String() string {
	return fmt.Sprintf("%d", id)
}
func (id ID) Int64() int64 {
	return int64(id)
}
func (id ID) Uint64() uint64 {
	return uint64(id)
}

type Id = ID

type SnowFlake struct {
	NodeId int64 //node id (0~1023)
}

type TxHandler interface {
	OnTransaction(tx *Engine) error
}

type nearby struct {
	strLngCol string  //lng name of table column
	strLatCol string  //lat name of table column
	strAS     string  //select xxx as yyy (alias)
	lng       float64 //marked lng
	lat       float64 //marked lat
	distance  float64 //distance of km
}

type Engine struct {
	ctx              context.Context
	strDSN           string                 // database source name
	dsn              dsnParameter           // driver name and parameters
	options          *dialOption            // database options
	db               *sqlx.DB               // DB instance masters
	replicas         []*sqlx.DB             // read only replica DB instances
	replicaSeq       *uint64                // round-robin sequence of replicas
	useReplica       bool                   // use replica for current query
	tx               *sqlx.Tx               // sql tx instance
	adapterType      types2.AdapterType     // what's adapter
	adapterCache     types2.AdapterType     // what's adapter of cache
	modelType        types2.ModelType       // model type
	operType         types2.OperType        // operation type
	expireTime       int                    // cache expire time of seconds
	bForce           bool                   // force update/insert read only column(s)
	bAutoRollback    bool                   // auto rollback when tx error occurred
	model            interface{}            // data model [struct object or struct slice]
	dict             map[string]interface{} // data model db dictionary
	strDatabaseName  string                 // database name
	strTableName     string                 // table name
	strPkName        string                 // primary key of table, default 'id'
	strPkValue       string                 // primary key's value
	strLimit         string                 // limit
	strOffset        string                 // offset (only for postgres)
	strDistinct      string                 // distinct
	strForUpdate     string                 // tx query for update
	strLockShareMode string                 // tx query lock share mode
	nullableColumns  []string               // nullable columns for update/insert
	excludeColumns   []string               // exclude columns for query: select xxx not contain exclude some columns
	selectColumns    []string               // columns to query: select
	conflictColumns  []string               // conflict key on duplicate set (just for postgresql)
	orderByColumns   []string               // order by columns
	groupByColumns   []string               // group by columns
	preloads         map[string][]any       // addPreload query and args
	havingCondition  string                 // having condition
	inConditions     []types2.Expr          // in condition
	notConditions    []types2.Expr          // not in condition
	andConditions    []types2.Expr          // and condition
	orConditions     []types2.Expr          // or condition
	dbTags           []string               // custom db tag names
	readOnly         []string               // read only column names
	slowQueryTime    int                    // slow query alert time (milliseconds)
	slowQueryOn      bool                   // enable slow query alert (default off)
	strCaseWhen      string                 // case..when...then...else...end
	nearby           *nearby                // nearby
	joins            []*Join                // inner/left/right/full-outer join(s)
	verbose          bool                   // more verbose
	hookMethods      *hookMethods           // hook methods
	insertIgnore     bool                   // insert ignore when conflict
	optfns           []Option               // option functions
	redisClient      *redigo.Client         // redis-go client
	idgen            *sonyflake.Sonyflake   // sonyflake id generator
}

func init() {
}

/*
// [mysql]    "mysql://root:123456@127.0.0.1:3306/test?charset=utf8mb4&timeout=60s&parseTime=true&loc=Local"
// [postgres] "postgres://root:123456@127.0.0.1:5432/test?sslmode=disable&search_path=public"
// [opengauss] "opengauss://root:123456@127.0.0.1:5432/test?sslmode=disable&search_path=public"
// [mssql]    "mssql://sa:123456@127.0.0.1:1433/mydb?instance=SQLExpress&windows=false"
// [sqlite]   "sqlite:///var/lib/test.db"
*/
func NewEngine(strUrl string, opts ...Option) (*Engine, error) {
	e := &Engine{
		strPkName:     types2.DEFAULT_PRIMARY_KEY_NAME,
		expireTime:    types2.DEFAULT_CAHCE_EXPIRE_SECONDS,
		slowQueryTime: types2.DEFAULT_SLOW_QUERY_ALERT_TIME,
		adapterType:   types2.AdapterSqlx_MySQL,
		preloads:      make(map[string][]any),
	}
	e.dbTags = append(e.dbTags, types2.TAG_NAME_DB, types2.TAG_NAME_SQLCA, types2.TAG_NAME_GORM, types2.TAG_NAME_XORM, types2.TAG_NAME_PROTOBUF)
	return e.open(strUrl, opts...)
}

// get data base driver name and data source name
func (e *Engine) getDriverNameAndDSN(adapterType types2.AdapterType, strUrl string) (driver dsnParameter) {

	switch adapterType {
	case types2.AdapterSqlx_MySQL:
		driver = e.parseMysqlUrl(strUrl)
	case types2.AdapterSqlx_Postgres, types2.AdapterSqlx_OpenGauss:
		driver = e.parsePostgresUrl(strUrl)
	case types2.AdapterSqlx_Sqlite:
		driver = e.parseSqliteUrl(strUrl)
	case types2.AdapterSqlx_Mssql:
		driver = e.parseMssqlUrl(strUrl)
	default:
		panic(fmt.Sprintf("unknown adapter [%s]", adapterType))
	}
	driver.DriverName = adapterType.DriverName()
	return
}

// open a database or cache connection pool
// strUrl:
//
//  1. data source name
//
//     [mysql]    open("mysql://root:123456@127.0.0.1:3306/test?charset=utf8mb4")
//     [postgres] open("postgres://root:123456@127.0.0.1:5432/test?sslmode=disable&search_path=public")
//     [opengauss] open("opengauss://root:123456@127.0.0.1:5432/test?sslmode=disable&search_path=public")
//     [mssql]    open("mssql://sa:123456@127.0.0.1:1433/mydb?instance=SQLExpress&windows=false")
//     [sqlite]   open("sqlite:///var/lib/test.db")
//
// options:
//  1. specify master or slave, MySQL/Postgres (optional)
func (e *Engine) open(strUrl string, opts ...Option) (*Engine, error) {

	var err error
	var adapter types2.AdapterType
	//var strDriverName, strDSN string
	us := strings.Split(strUrl, urlSchemeSep)
	if len(us) != 2 { //default mysql
		adapter = types2.AdapterSqlx_MySQL
		e.dsn = e.parseMysqlDSN(adapter, strUrl)
	} else {
		adapter = types2.GetAdapterType(us[0])
		e.dsn = e.getDriverNameAndDSN(adapter, strUrl)
	}
	var param = &e.dsn
	e.adapterType = adapter
	var db *sqlx.DB
	dialOptions := parseDialOption(opts...)
	if dialOptions.Debug {
		log.SetLevel(log.LevelDebug)
	}
	if dialOptions.SSH != nil { //SSH tunnel enable
		param = dialOptions.SSH.openSSHTunnel(param)
	}

	if rc := dialOptions.RedisConfig; rc != nil {
		var redisOpts = []redigo.Option{
			redigo.WithAddress(rc.Address),
			redigo.WithPassword(rc.Password),
			redigo.WithDB(rc.DB),
			redigo.WithMaxIdle(rc.MaxIdle),
			redigo.WithMaxActive(rc.MaxActive),
			redigo.WithClientName(rc.ClientName),
			redigo.WithWait(true),
			redigo.WithMaxConnLifetime(rc.MaxConnLifetime),
			redigo.WithSkipVerify(rc.SkipVerify),
			redigo.WithUseTLS(rc.UseTLS),
			redigo.WithSentinel(rc.SentinelConfig),
		}
		if rc.ConnTimeout != nil {
			redisOpts = append(redisOpts, redigo.WithConnTimeout(*rc.ConnTimeout))
		}
		if rc.TlsConfig != nil {
			redisOpts = append(redisOpts, redigo.WithTLSConfig(rc.TlsConfig))
		}
		if e.redisClient == nil {
			e.redisClient = redigo.NewClient(redisOpts...)
		}
	}
	if db, err = sqlx.Open(param.DriverName, param.DSN); err != nil {
		//log.Errorf("open database driver name [%v] DSN [%v] error [%v]", dsn.strDriverName, parameter.strDSN, err.Error())
		return nil, err
	}
	if err = db.Ping(); err != nil {
		//log.Errorf("ping database driver name [%v] DSN [%v] error [%v]", dsn.strDriverName, parameter.strDSN, err.Error())
		return nil, err
	}

	if dialOptions.Max < dialOptions.Idle {
		return nil, fmt.Errorf("dial max connections can't less than idle connections")
	}
	param.SetMax(dialOptions.Max)
	param.SetIdle(dialOptions.Idle)
	if param.Max != 0 {
		db.SetMaxOpenConns(param.Max)
	}
	if param.Idle != 0 {
		db.SetMaxIdleConns(param.Idle)
	}
	e.setDB(db)

	e.idgen = e.newSonyflake()
	e.strDSN = strUrl
	e.options = dialOptions
	e.optfns = opts
	if err = e.openReplicas(dialOptions); err != nil {
		_ = db.Close()
		e.closeReplicas()
		return nil, err
	}
	return e, nil
}

// openReplicas opens all read only replica connections configured by WithReplicas
func (e *Engine) openReplicas(dialOptions *dialOption) error {
	if dialOptions == nil || len(dialOptions.Replicas) == 0 {
		return nil
	}
	for _, addr := range dialOptions.Replicas {
		if strings.TrimSpace(addr) == "" {
			continue
		}
		p, err := e.buildReplicaDSN(addr)
		if err != nil {
			return err
		}
		db, err := sqlx.Open(p.DriverName, p.DSN)
		if err != nil {
			return fmt.Errorf("open replica [%s] error: %w", addr, err)
		}
		if err = db.Ping(); err != nil {
			_ = db.Close()
			return fmt.Errorf("ping replica [%s] error: %w", addr, err)
		}
		if p.Max > 0 {
			db.SetMaxOpenConns(p.Max)
		}
		if p.Idle > 0 {
			db.SetMaxIdleConns(p.Idle)
		}
		e.replicas = append(e.replicas, db)
	}
	if len(e.replicas) > 0 {
		e.replicaSeq = new(uint64)
	}
	return nil
}

func (e *Engine) closeReplicas() {
	for _, db := range e.replicas {
		if db != nil {
			_ = db.Close()
		}
	}
	e.replicas = nil
	e.replicaSeq = nil
}

// buildReplicaDSN builds replica DSN.
// If addr is a full database URL (eg. "mysql://user:password@127.0.0.1:3306/db?charset=utf8mb4"),
// it is parsed independently so replica can use its own account, password, database and parameters.
// Otherwise addr is treated as host:port only and inherits connection settings from master.
func (e *Engine) buildReplicaDSN(addr string) (p dsnParameter, err error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return p, fmt.Errorf("replica address is empty")
	}
	if idx := strings.Index(addr, urlSchemeSep); idx > 0 {
		strScheme := addr[:idx]
		adapter := types2.GetAdapterType(strScheme)
		if adapter == 0 {
			return p, fmt.Errorf("unknown replica adapter [%s]", strScheme)
		}
		if adapter != e.adapterType {
			return p, fmt.Errorf("replica adapter [%s] does not match master adapter [%s]", adapter.String(), e.adapterType.String())
		}
		if adapter == types2.AdapterSqlx_Sqlite {
			return p, fmt.Errorf("replica is not supported for adapter [%s]", adapter.String())
		}
		// parse full URL with a temporary engine to avoid overwriting master database name
		tmp := &Engine{}
		p = tmp.getDriverNameAndDSN(adapter, addr)
		if p.DriverName == "" || p.DSN == "" {
			return dsnParameter{}, fmt.Errorf("invalid replica address [%s]", addr)
		}
		if p.Max == 0 {
			p.Max = e.dsn.Max
		}
		if p.Idle == 0 {
			p.Idle = e.dsn.Idle
		}
	} else {
		host, err := parseReplicaHost(addr)
		if err != nil {
			return p, err
		}
		ip, port := getHostPort(host)
		p = e.dsn
		p.Host, p.Ip, p.Port = host, ip, port
		switch e.adapterType {
		case types2.AdapterSqlx_MySQL:
			p.DSN = buildMysqlDSN(p.User, p.Password, p.Host, p.DB, p.Queries)
		case types2.AdapterSqlx_Postgres, types2.AdapterSqlx_OpenGauss:
			p.DSN = buildPostgresDSN(ip, port, p.User, p.Password, p.DB, p.Queries)
		case types2.AdapterSqlx_Mssql:
			p.DSN = buildMssqlDSN(ip, port, p.User, p.Password, p.DB, p.Queries)
		default:
			return p, fmt.Errorf("replica is not supported for adapter [%s]", e.adapterType.String())
		}
	}
	if e.options != nil && e.options.SSH != nil {
		sshCopy := *e.options.SSH
		sshCopy.tunnel = nil
		p = *sshCopy.openSSHTunnel(&p)
	}
	return p, nil
}

func parseReplicaHost(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", fmt.Errorf("replica address is empty")
	}
	if strings.HasPrefix(addr, "tcp://") {
		addr = strings.TrimPrefix(addr, "tcp://")
	}
	addr = strings.TrimSuffix(addr, "/")
	idx := strings.LastIndex(addr, ":")
	if idx <= 0 || idx == len(addr)-1 || strings.Count(addr, ":") != 1 {
		return "", fmt.Errorf("invalid replica address [%s], expected host:port", addr)
	}
	return addr, nil
}

func buildMysqlDSN(user, password, host, db string, queries map[string]string) string {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s", user, password, host, db)
	var kvs []string
	for k, v := range queries {
		kvs = append(kvs, fmt.Sprintf("%s=%s", k, v))
	}
	if len(kvs) > 0 {
		dsn += "?" + strings.Join(kvs, "&")
	}
	return dsn
}

func (e *Engine) newSonyflake() *sonyflake.Sonyflake {
	var st sonyflake.Settings
	st.MachineID = getMachineIdFunc()
	return sonyflake.NewSonyflake(st)
}

// Use switch database (returns a new instance)
func (e *Engine) Use(strDatabaseName string) (*Engine, error) {
	var strUrl = e.strDSN
	us := strings.Split(strUrl, urlSchemeSep)
	if len(us) != 2 { //mysql raw database source name
		strUrl = rawMySql2Url(strUrl)
	}
	ui := ParseUrl(strUrl)
	if ui == nil {
		return nil, log.Errorf("url %s invalid", strUrl)
	}
	ui.Path = fmt.Sprintf("/%s", strDatabaseName)
	return NewEngine(ui.Url(), e.optfns...)
}

// Attach attach from a exist sqlx db instance
func (e *Engine) Attach(strDatabaseName string, db *sqlx.DB) *Engine {
	e.setDB(db)
	e.setDatabaseName(strDatabaseName)
	return e
}

// SetLogFile set log file
func (e *Engine) SetLogFile(strPath string) {
	log.SetFileName(strPath)
}

// Debug log debug mode on or off
func (e *Engine) Debug(args ...any) *Engine {
	if len(args) == 0 {
		e.verbose = true
	} else {
		e.verbose = args[0].(bool)
	}
	return e
}

// Model orm model
// use to get result set, support single struct object or slice [pointer type]
// notice: will clone a new engine object for orm operations(query/update/insert/upsert)
func (e *Engine) Model(args ...interface{}) *Engine {
	return e.clone(args...)
}

// Table set orm query table name(s) expression
// when your struct type name is not a table name
func (e *Engine) Table(exprs ...string) *Engine {
	return e.From(exprs...)
}

// From alias of Table method
func (e *Engine) From(exprs ...string) *Engine {
	assert(exprs, "from express is nil")
	e.setTableName(exprs...)
	return e
}

// SetPkName set orm primary key's name, default named 'id'
func (e *Engine) SetPkName(strName string) *Engine {
	assert(strName, "name is nil")
	e.strPkName = strName
	return e
}

func (e *Engine) GetPkName() string {
	return e.strPkName
}

// Id set orm primary key's value
func (e *Engine) Id(value any) *Engine {
	e.setPkValue(value)
	return e
}

// Select orm select/update columns
func (e *Engine) Select(columns ...string) *Engine {
	e.setSelectColumns(columns...)
	return e
}

// Exclude exclude orm select/update columns
func (e *Engine) Exclude(columns ...string) *Engine {
	e.setExcludeColumns(columns...)
	return e
}

// Omit same as Exclude
func (e *Engine) Omit(columns ...string) *Engine {
	e.setExcludeColumns(columns...)
	return e
}

// Distinct set distinct when select
func (e *Engine) Distinct() *Engine {
	e.setDistinct()
	return e
}

// Where orm where condition
func (e *Engine) Where(query any, args ...any) *Engine {
	return e.setNormalCondition(query, args...)
}

func (e *Engine) And(query any, args ...any) *Engine {
	return e.setNormalCondition(query, args...)
}

func (e *Engine) Or(query any, args ...any) *Engine {
	var strSql string
	qt := parseQueryInterface(query)
	switch qt {
	case queryInterface_String:
		strSql = query.(string)
		assert(strSql, "query statement is empty")
		expr := e.buildSqlExpr(strSql, args...)
		e.setOr(expr)
	case queryInterface_Map:
		e.parseQueryOrMap(query)
	}
	return e
}

// OnConflict set the conflict columns for upsert
// only for postgresql
func (e *Engine) OnConflict(columns ...string) *Engine {
	e.setConflictColumns(columns...)
	return e
}

// Limit query limit
// Limit(10) - query records limit 10 (mysql/postgres)
func (e *Engine) Limit(args ...int) *Engine {

	//TODO postgresql/mssql limit statement
	nArgs := len(args)
	if nArgs == 0 {
		return e
	}

	switch e.adapterType {
	case types2.AdapterSqlx_Mssql:
		{
			e.setLimit(fmt.Sprintf("TOP %v", args[0]))
		}
	default:
		{
			if nArgs == 1 {
				e.setLimit(fmt.Sprintf("LIMIT %v", args[0]))
			} else if nArgs == 2 {
				e.setLimit(fmt.Sprintf("LIMIT %v,%v", args[0], args[1]))
			}
		}
	}

	return e
}

func (e *Engine) pageOffset() bool {
	return !e.options.DisableOffset
}

// Page page query
//
//	SELECT ... FROM ... WHERE ... LIMIT (pageNo*pageSize), pageSize
func (e *Engine) Page(pageNo, pageSize int) *Engine {
	if pageNo < 0 || pageSize <= 0 {
		return e
	}
	if e.pageOffset() && pageNo > 0 {
		pageNo -= 1
	}
	return e.Limit(pageNo*pageSize, pageSize)
}

// Offset query offset (for mysql/postgres)
func (e *Engine) Offset(offset int) *Engine {
	e.setOffset(fmt.Sprintf("OFFSET %v", offset))
	return e
}

// Having having [condition]
func (e *Engine) Having(strFmt string, args ...any) *Engine {
	expr := e.buildSqlExpr(strFmt, args...)
	e.setHaving(expr.RawSQL(e.GetAdapter()))
	return e
}

// OrderBy order by [field1,field2...] [ASC]
func (e *Engine) OrderBy(orders ...string) *Engine {
	e.setOrderBy(orders...)
	return e
}

// Asc order by [field1,field2...] asc
func (e *Engine) Asc(columns ...string) *Engine {

	if len(columns) == 0 {
		e.setAscColumns(e.orderByColumns...) // default order by columns as asc
	} else {
		e.setAscColumns(columns...) //custom order by asc columns
	}
	return e
}

// Desc order by [field1,field2...] desc
func (e *Engine) Desc(columns ...string) *Engine {

	if len(columns) == 0 {
		e.setDescColumns(e.orderByColumns...) // default order by columns as desc
	} else {
		e.setDescColumns(columns...) //custom order by desc columns
	}
	return e
}

// In `field_name` IN ('1','2',...)
func (e *Engine) In(strColumn string, args ...any) *Engine {
	v := e.buildSqlExpr(strColumn, args...)
	e.inConditions = append(e.inConditions, v)
	return e
}

// NotIn `field_name` NOT IN ('1','2',...)
func (e *Engine) NotIn(strColumn string, args ...any) *Engine {
	v := e.buildSqlExpr(strColumn, args...)
	e.notConditions = append(e.notConditions, v)
	return e
}

// GroupBy group by [field1,field2...]
func (e *Engine) GroupBy(columns ...string) *Engine {
	e.setGroupBy(columns...)
	return e
}

// UseReplica makes the next query operation read from a replica connection (round-robin if multiple replicas).
// If no replica is configured, the query falls back to master.
func (e *Engine) UseReplica() *Engine {
	e.useReplica = true
	return e
}

// Query orm query
// return rows affected and error, if err is not nil must be something wrong
// NOTE: Model function is must be called before call this function
// if slave == true, try query from a slave connection, if not exist query from master
func (e *Engine) Query() (rowsAffected int64, err error) {
	//assert(e.model, "model is nil, please call Model method first")
	assert(e.strTableName, "table name not found")
	defer e.cleanWhereCondition()
	if e.options.DefaultLimit > 0 && e.strLimit == "" {
		e.setLimit(fmt.Sprintf("LIMIT %v", e.options.DefaultLimit))
	}

	strRawSql, _ := e.makeSQL(types2.OperType_Query, true)
	stop := e.SqlCounter()
	defer stop("SQL [%s]", strRawSql)
	if err = e.execBeforeQueryHooks(); err != nil {
		return 0, err
	}
	rowsAffected, err = e.execQuery()
	if err != nil {
		return 0, log.Errorf("caller [%v] SQL [%s] error: %s", e.getCaller(2), strRawSql, err.Error())
	}
	e.printVerbose("caller [%v] rows [%v] SQL [%s]", e.getCaller(2), rowsAffected, strRawSql)
	if err = e.execAfterQueryHooks(rowsAffected); err != nil {
		return 0, err
	}
	if err = e.handlePreloads(); err != nil {
		return 0, log.Errorf("handle preloads error: %s", err.Error())
	}
	return rowsAffected, nil
}

// QueryEx orm query with total count
// return rows affected and error, if err is not nil must be something wrong
// NOTE: Model function is must be called before call this function
// if slave == true, try query from a slave connection, if not exist query from master
func (e *Engine) QueryEx() (rowsAffected, total int64, err error) {
	//assert(e.model, "model is nil, please call Model method first")
	assert(e.strTableName, "table name not found")
	defer e.cleanWhereCondition()
	if e.options.DefaultLimit > 0 && e.strLimit == "" {
		e.setLimit(fmt.Sprintf("LIMIT %v", e.options.DefaultLimit))
	}
	strSql, _ := e.makeSQL(types2.OperType_Query, true)
	stop := e.SqlCounter()
	defer stop("SQL [%s]", strSql)

	if err = e.execBeforeQueryHooks(); err != nil {
		return 0, 0, err
	}

	strCountSql := e.makeSqlxQueryCount(false)
	rowsAffected, total, err = e.execQueryEx(strCountSql)
	if err != nil {
		return 0, 0, err
	}
	e.printVerbose("caller [%v] rows [%v] query [%s]", e.getCaller(2), rowsAffected, strSql)
	if err = e.execAfterQueryHooks(rowsAffected); err != nil {
		return 0, 0, err
	}
	if err = e.handlePreloads(); err != nil {
		return 0, 0, log.Errorf("handle preloads error: %s", err.Error())
	}
	return rowsAffected, total, nil
}

// MustFind orm find data records, returns error if not found
func (e *Engine) MustFind() (rowsAffected int64, err error) {
	rowsAffected, err = e.Query()
	if rowsAffected == 0 {
		return 0, ErrRecordNotFound
	}
	return rowsAffected, err
}

// Ignore insert ignore when primary key conflict
func (e *Engine) Ignore() *Engine {
	e.insertIgnore = true
	return e
}

// Insert orm insert
// return last insert id and error, if err is not nil must be something wrong
// NOTE: Model function is must be called before call this function
func (e *Engine) Insert() (lastInsertId, rowsAffected int64, err error) {
	//assert(e.model, "model is nil, please call Model method first")
	assert(e.strTableName, "table name not found")
	defer e.cleanWhereCondition()
	if err = e.execBeforeCreateHooks(); err != nil {
		return 0, 0, log.Errorf(err.Error())
	}
	var strSql string
	strSql, _ = e.makeSQL(types2.OperType_Insert, true)
	stop := e.SqlCounter()
	defer stop("SQL [%s]", strSql)

	switch e.adapterType {
	case types2.AdapterSqlx_Mssql:
		{
			strSql = e.mssqlQueryInsert(strSql)
		}
	case types2.AdapterSqlx_Postgres, types2.AdapterSqlx_OpenGauss:
		{
			strSql = e.postgresQueryInsert(strSql)
		}
	}

	if e.operType == types2.OperType_Tx {
		lastInsertId, rowsAffected, err = e.TxExec(strSql)
	} else {
		lastInsertId, rowsAffected, err = e.mysqlExec(strSql)
	}
	if err != nil {
		return 0, 0, log.Errorf("caller [%v] query [%s] error: %v", e.getCaller(2), strSql, err.Error())
	}
	e.printVerbose("caller [%v] last id [%v] SQL [%s]", e.getCaller(2), lastInsertId, strSql)
	if err = e.execAfterCreateHooks(); err != nil {
		return 0, 0, log.Errorf(err.Error())
	}
	return
}

// Upsert orm insert or update if key(s) conflict
// return last insert id and error, if err is not nil must be something wrong, if your primary key is not a int/int64 type, maybe id return 0
// NOTE: Model function is must be called before call this function and call OnConflict function when you are on postgresql
// updates -> customize updates condition when key(s) conflict
// [MySQL]
// INSERT INTO messages(id, message_type, unread_count) VALUES('10000', '2', '1', '3')
// ON DUPLICATE KEY UPDATE ...
// ---------------------------------------------------------------------------------------------------------------------------------------
// ---------------------------------------------------------------------------------------------------------------------------------------
func (e *Engine) Upsert() (lastInsertId int64, err error) {

	//assert(e.model, "model is nil, please call Model method first")
	assert(e.strTableName, "table name not found")

	defer e.cleanWhereCondition()

	strSql, _ := e.makeSQL(types2.OperType_Upsert, true)
	stop := e.SqlCounter()
	defer stop("SQL [%s]", strSql)

	switch e.adapterType {
	case types2.AdapterSqlx_Mssql:
		{
			if e.operType == types2.OperType_Tx {
				return 0, log.Errorf("MSSQL can not use upsert on tx mode")
			}
			lastInsertId, err = e.mssqlUpsert(e.makeSqlxInsert())
		}
	case types2.AdapterSqlx_Postgres, types2.AdapterSqlx_OpenGauss:
		{
			if e.operType == types2.OperType_Tx {
				return 0, log.Errorf("Postgres can not use upsert on tx mode")
			}
			lastInsertId, err = e.postgresQueryUpsert(strSql)
		}
	default:
		{
			lastInsertId, err = e.mysqlQueryUpsert(strSql)
		}
	}
	if err != nil {
		return 0, log.Errorf("caller [%v] query [%s] error: %v", e.getCaller(2), strSql, err.Error())
	}
	//e.printVerbose("caller [%v] last id [%v] SQL [%s]", e.getCaller(2), lastInsertId, strSql)
	return
}

// Update orm update from model
// columns... if set, columns will be updated, if none all columns in model will be updated except primary key
// return rows affected and error, if err is not nil must be something wrong
// NOTE: Model function is must be called before call this function
func (e *Engine) Update() (rowsAffected int64, err error) {
	//assert(e.model, "model is nil, please call Model method first")
	assert(e.strTableName, "table name not found")
	assert(e.getSelectColumns(), "update columns is not set, please call Select method")
	defer e.cleanWhereCondition()

	if err = e.execBeforeUpdateHooks(); err != nil {
		return 0, log.Errorf(err.Error())
	}

	strSql, _ := e.makeSQL(types2.OperType_Update, true)
	stop := e.SqlCounter()
	defer stop("SQL [%s]", strSql)

	var r sql.Result
	query, args := e.makeSQL(types2.OperType_Update, false)

	r, err = e.exec(query, args...)
	if err != nil {
		log.Errorf("caller [%v] query [%s] args %v error: %v", e.getCaller(2), query, args, err.Error())
		return
	}
	rowsAffected, err = r.RowsAffected()
	if err != nil {
		return 0, log.Errorf(err.Error())
	}
	e.printVerbose("caller [%v] rows [%v] SQL [%s]", e.getCaller(2), rowsAffected, strSql)
	if err = e.execAfterUpdateHooks(); err != nil {
		return 0, log.Errorf(err.Error())
	}
	return rowsAffected, nil
}

// Delete orm delete record(s) from db
func (e *Engine) Delete() (rowsAffected int64, err error) {
	if err = e.execBeforeDeleteHooks(); err != nil {
		return 0, log.Errorf(err.Error())
	}

	strSql, args := e.makeSQL(types2.OperType_Delete, true)
	defer e.cleanWhereCondition()
	stop := e.SqlCounter()
	defer stop("SQL [%s]", strSql)

	var r sql.Result
	r, err = e.exec(strSql, args...)
	if err != nil {
		log.Errorf("caller [%v] query [%s] error: %v", e.getCaller(2), strSql, err.Error())
		return
	}
	rowsAffected, err = r.RowsAffected()
	if err != nil {
		return 0, err
	}
	e.printVerbose("caller [%v] rows [%v] SQL [%s]", e.getCaller(2), rowsAffected, strSql)
	if err = e.execAfterDeleteHooks(); err != nil {
		return 0, log.Errorf(err.Error())
	}
	return rowsAffected, nil
}

// QueryRaw use raw sql to query results
// return rows affected and error, if err is not nil must be something wrong
// NOTE: Model function is must be called before call this function
func (e *Engine) QueryRaw(query string, args ...any) (rowsAffected int64, err error) {

	assert(query, "query sql string is nil")
	//assert(e.model, "model is nil, please call Model method first")

	var rows *sqlx.Rows
	var strSql string
	var expr = e.buildSqlExpr(query, args...)
	strSql = expr.RawSQL(e.GetAdapter())

	stop := e.SqlCounter()
	defer stop("SQL [%s]", strSql)

	if rows, err = e.queryx(expr.SQL, expr.Vars...); err != nil {
		log.Errorf("caller [%v] query [%s] args %v error: %v", e.getCaller(2), query, args, err.Error())
		return
	}

	defer rows.Close()
	rowsAffected, err = e.fetchRows(rows.Rows)
	if err != nil {
		log.Errorf(err.Error())
		return 0, err
	}
	e.printVerbose("caller [%v] rows [%v] SQL [%s]", e.getCaller(2), rowsAffected, strSql)
	return rowsAffected, nil
}

// QueryMap use raw sql to query results into a map slice (model type is []map[string]string)
// return results and error
// NOTE: Model function is must be called before call this function
func (e *Engine) QueryMap(query string, args ...any) (rowsAffected int64, err error) {
	assert(query, "query sql string is nil")
	//assert(e.model, "model is nil, please call Model method first")
	var expr = e.buildSqlExpr(query, args...)
	strSql := expr.RawSQL(e.GetAdapter())

	stop := e.SqlCounter()
	defer stop("SQL [%s]", strSql)

	var queryer sqlx.Queryer
	if e.operType == types2.OperType_Tx {
		queryer = e.tx
	} else {
		queryer = e.getQueryDB()
	}
	if err = e.execBeforeQueryHooks(); err != nil {
		return 0, err
	}
	var rows *sqlx.Rows
	if rows, err = queryer.Queryx(expr.SQL, expr.Vars...); err != nil {
		log.Errorf("caller [%v] query [%s] args %v error: %v", e.getCaller(2), query, args, err.Error())
		return
	}

	defer rows.Close()
	for rows.Next() {
		rowsAffected++
		fetcher, _ := e.getFetcher(rows.Rows)
		*e.model.(*[]map[string]string) = append(*e.model.(*[]map[string]string), fetcher.mapValues)
	}
	e.printVerbose("caller [%v] rows [%v] SQL [%s]", e.getCaller(2), rowsAffected, strSql)
	if err = e.execAfterQueryHooks(rowsAffected); err != nil {
		return 0, err
	}
	return rowsAffected, nil
}

// ExecRaw use raw sql to insert/update database, results can not be cached to redis/memcached/memory...
// return rows affected and error, if err is not nil must be something wrong
func (e *Engine) ExecRaw(query string, args ...any) (rowsAffected, lastInsertId int64, err error) {

	assert(query, "query sql string is nil")
	var expr = e.buildSqlExpr(query, args...)
	strSql := expr.RawSQL(e.GetAdapter())

	var r sql.Result

	log.Debugf("exec [%v]", strSql)
	stop := e.SqlCounter()
	defer stop("SQL [%s]", strSql)

	if r, err = e.exec(expr.SQL, expr.Vars...); err != nil {
		return
	}

	rowsAffected, err = r.RowsAffected()
	if err != nil {
		return
	}
	lastInsertId, _ = r.LastInsertId() //MSSQL Server not support last insert id
	e.printVerbose("caller [%v] rows [%v] last id [%v] SQL [%s]", e.getCaller(2), rowsAffected, lastInsertId, strSql)
	return rowsAffected, lastInsertId, nil
}

// Force force update/insert read only column(s)
func (e *Engine) Force() *Engine {
	e.bForce = true
	return e
}

// Close disconnect all database connections
func (e *Engine) Close() *Engine {
	if e.db != nil {
		_ = e.db.Close()
	}
	e.closeReplicas()
	return e
}

func (e *Engine) AutoRollback() *Engine {
	e.bAutoRollback = true
	return e
}

func (e *Engine) CountRows() (count int64, err error) {
	assert(e.strDatabaseName, "table name requires")
	strCountSql := e.makeSqlxQueryCount(true)

	var rowsCount *sql.Rows
	if rowsCount, err = e.query(strCountSql); err != nil {
		return 0, err
	}
	e.printVerbose("caller [%v] SQL [%s]", e.getCaller(2), strCountSql)
	defer rowsCount.Close()
	for rowsCount.Next() {
		_ = rowsCount.Scan(&count)
	}
	return count, nil
}

func (e *Engine) TxBegin() (*Engine, error) {
	return e.newTx()
}

func (e *Engine) TxGet(dest any, strSql string, args ...any) (count int64, err error) {
	assert(e.tx, "tx instance is nil")
	return e.txQuery(dest, strSql, args...)
}

func (e *Engine) TxExec(query string, args ...any) (lastInsertId, rowsAffected int64, err error) {
	assert(e.tx, "tx instance is nil")
	var result sql.Result
	var expr = e.buildSqlExpr(query, args...)
	strSql := expr.RawSQL(e.GetAdapter())

	stop := e.SqlCounter()
	defer stop("TX [%s]", strSql)

	result, err = e.tx.Exec(expr.SQL, expr.Vars...)
	if err != nil {
		e.autoRollback()
		return
	}
	lastInsertId, _ = result.LastInsertId()
	rowsAffected, _ = result.RowsAffected()
	e.printVerbose("caller [%v] rows [%v] last id [%v] SQL [%s]", e.getCaller(2), rowsAffected, lastInsertId, strSql)
	return
}

func (e *Engine) TxRollback() error {
	assert(e.tx, "tx instance is nil")
	return e.txRollback()
}

func (e *Engine) TxCommit() error {
	assert(e.tx, "tx instance is nil")
	return e.txCommit()
}

// make SQL from orm model and operation type
func (e *Engine) ToSQL(operType types2.OperType) (strSql string) {

	switch operType {
	case types2.OperType_Query:
		strSql, _ = e.makeSqlxQuery(true)
	case types2.OperType_Update:
		strSql, _ = e.makeSqlxUpdate(true)
	case types2.OperType_Insert:
		strSql = e.makeSqlxInsert()
	case types2.OperType_Upsert:
		strSql = e.makeSqlxUpsert()
	case types2.OperType_Delete:
		strSql, _ = e.makeSqlxDelete(true)
	case types2.OperType_ForUpdate:
		strSql, _ = e.makeSqlxForUpdate(true)
	default:
		log.Errorf("operation illegal")
	}
	return strSql
}

// SetCustomTag set your customer tag for db query/insert/update (eg. go structure generated by protobuf not contain 'db' tag)
// this function must calls before Model()
func (e *Engine) SetCustomTag(tagNames ...string) *Engine {
	if len(tagNames) > 0 {
		e.dbTags = append(e.dbTags, tagNames...)
	}
	return e
}

// Ping ping database
func (e *Engine) Ping() (err error) {
	if err = e.db.Ping(); err != nil {
		log.Errorf("ping database error [%v]", err.Error())
		return
	}
	return nil
}

// SetReadOnly set read only columns
func (e *Engine) SetReadOnly(columns ...string) {
	e.readOnly = columns
}

// TxHandle execute transaction by customize handler
// auto rollback when handler return error
func (e *Engine) TxHandle(handler TxHandler) (err error) {
	var tx *Engine
	stop := e.SqlCounter()
	defer stop("TxHandle")
	if tx, err = e.TxBegin(); err != nil {
		return err
	}
	if err = handler.OnTransaction(tx); err != nil {
		_ = tx.TxRollback()
		return
	}
	return tx.TxCommit()
}

// TxFunc execute transaction by customize function
//
//	auto rollback when function return error
func (e *Engine) TxFunc(fn func(tx *Engine) error) (err error) {
	var tx *Engine
	stop := e.SqlCounter()
	defer stop("TxFunc")
	defer func() {
		// 这是一个安全措施，防止因为代码panic导致连接泄露
		if r := recover(); r != nil {
			_ = tx.TxRollback()
			panic(r) // 重新抛出 panic
		}
	}()
	if tx, err = e.TxBegin(); err != nil {
		return err
	}

	if err = fn(tx); err != nil {
		_ = tx.TxRollback()
		return
	}
	return tx.TxCommit()
}

// TxFuncContext execute transaction by customize function with context
//
//	auto rollback when function return error
func (e *Engine) TxFuncContext(ctx context.Context, fn func(ctx context.Context, tx *Engine) error) (err error) {
	var tx *Engine
	stop := e.SqlCounter()
	defer stop("TxFuncContext")
	if tx, err = e.TxBegin(); err != nil {
		return
	}
	if err = fn(ctx, tx); err != nil {
		_ = tx.TxRollback()
		return
	}
	return tx.TxCommit()
}

// QueryJson query result marshal to json
func (e *Engine) QueryJson() (s string, err error) {
	var count int64
	count, err = e.Query()
	if err != nil {
		log.Errorf(err.Error())
		return
	}
	if count != 0 && e.model != nil {
		var data []byte
		if data, err = json.Marshal(e.model); err != nil {
			return s, err
		}
		s = string(data)
	}
	return s, nil
}

// SlowQuery slow query alert on or off
//
//	on -> true/false
//	ms -> milliseconds (can be 0 if on is false)
func (e *Engine) SlowQuery(on bool, ms int) {
	e.slowQueryOn = on
	if on {
		e.slowQueryTime = ms
	}
}

func (e *Engine) Case(strThen string, strWhen string, args ...any) *CaseWhen {
	cw := &CaseWhen{
		e: e,
	}
	cw.whens = append(cw.whens, &when{
		strThen: strThen,
		strWhen: e.buildSqlExpr(strWhen, args...).RawSQL(e.GetAdapter()),
	})
	return cw
}

/*
NearBy
-- select geo point as distance where distance <= n km (float64)
SELECT

	a.*,
	(
	6371 * ACOS (
	COS( RADIANS( a.lat ) ) * COS( RADIANS( 28.8039097230 ) ) * COS(
	  RADIANS( 121.5619236231 ) - RADIANS( a.lng )
	 ) + SIN( RADIANS( a.lat ) ) * SIN( RADIANS( 28.8039097230 ) )
	)
	) AS distance

FROM

	t_address a

HAVING distance <= 200 -- less than or equal 200km
ORDER BY

	distance
	LIMIT 10
*/
func (e *Engine) NearBy(strLngCol, strLatCol, strAS string, lng, lat, distance float64) *Engine {
	e.nearby = &nearby{
		strLngCol: strLngCol,
		strLatCol: strLatCol,
		strAS:     strAS,
		lng:       lng,
		lat:       lat,
		distance:  distance,
	}
	return e
}

// GeoHash encode geo hash string (precision 1~8)
//
//	returns geo hash and neighbors areas
func (e *Engine) GeoHash(lng, lat float64, precision int) (strGeoHash string, strNeighbors []string) {
	strGeoHash, _ = geohash.Encode(lat, lng, precision)
	strNeighbors = geohash.GetNeighbors(lat, lng, precision)
	return
}

func (e *Engine) JsonMarshal(v any) (strJson string) {
	if data, err := json.Marshal(v); err != nil {
		log.Errorf(err.Error())
	} else {
		strJson = string(data)
	}
	return
}

func (e *Engine) JsonUnmarshal(strJson string, v any) (err error) {
	err = json.Unmarshal([]byte(strJson), v)
	return
}

func (e *Engine) InnerJoin(strTableName string) *Join {
	return &Join{
		e:            e,
		jt:           JoinType_Inner,
		strTableName: strTableName,
	}
}

func (e *Engine) LeftJoin(strTableName string) *Join {
	return &Join{
		e:            e,
		jt:           JoinType_Left,
		strTableName: strTableName,
	}
}

func (e *Engine) RightJoin(strTableName string) *Join {
	return &Join{
		e:            e,
		jt:           JoinType_Right,
		strTableName: strTableName,
	}
}

func (e *Engine) GetAdapter() types2.AdapterType {
	return e.adapterType
}

func (e *Engine) Count(strColumn string, as ...string) *Engine {
	return e.Select(e.aggFunc(types2.DATABASE_KEY_NAME_COUNT, strColumn, as...))
}

func (e *Engine) Sum(strColumn string, as ...string) *Engine {
	return e.Select(e.aggFunc(types2.DATABASE_KEY_NAME_SUM, strColumn, as...))
}

func (e *Engine) Avg(strColumn string, as ...string) *Engine {
	return e.Select(e.aggFunc(types2.DATABASE_KEY_NAME_AVG, strColumn, as...))
}

func (e *Engine) Min(strColumn string, as ...string) *Engine {
	return e.Select(e.aggFunc(types2.DATABASE_KEY_NAME_MIN, strColumn, as...))
}

func (e *Engine) Max(strColumn string, as ...string) *Engine {
	return e.Select(e.aggFunc(types2.DATABASE_KEY_NAME_MAX, strColumn, as...))
}

func (e *Engine) Round(strColumn string, round int, as ...string) *Engine {
	return e.Select(e.roundFunc(strColumn, round, as...))
}

func (e *Engine) Like(strColumn, keyword string) *Engine {
	switch e.adapterType {
	case types2.AdapterSqlx_MySQL:
		e.And(fmt.Sprintf("LOCATE('%s', %s)", keyword, strColumn))
	default:
		e.And(fmt.Sprintf("%s LIKE '%%%s%%'", strColumn, keyword))
	}
	return e
}

func (e *Engine) Likes(kvs map[string]any) *Engine {
	var likes []string
	for k, v := range kvs {
		likes = append(likes, fmt.Sprintf(" %s LIKE '%%%v%%' ", k, v))
	}
	strLikes := strings.Join(likes, types2.DATABASE_KEY_NAME_OR)
	strLikes = "(" + strLikes + ")"
	return e.And(strLikes)
}

func (e *Engine) IsNull(strColumn string) *Engine {
	e.And(strColumn + " IS NULL")
	return e
}

func (e *Engine) Equal(strColumn string, value any) *Engine {
	e.And(strColumn, indirectValue(value))
	return e
}

// Eq alias of Equal
func (e *Engine) Eq(strColumn string, value any) *Engine {
	return e.Equal(strColumn, indirectValue(value))
}

// Ne not equal
func (e *Engine) Ne(strColumn string, value any) *Engine {
	return e.And(strColumn+" != ?", indirectValue(value))
}

func (e *Engine) GreaterThan(strColumn string, value any) *Engine {
	e.And(strColumn+" > ?", indirectValue(value))
	return e
}

// Gt alias of GreaterThan
func (e *Engine) Gt(strColumn string, value any) *Engine {
	return e.GreaterThan(strColumn, indirectValue(value))
}

func (e *Engine) GreaterEqual(strColumn string, value any) *Engine {
	e.And(strColumn+" >= ?", indirectValue(value))
	return e
}

// Gte alias of GreaterEqual
func (e *Engine) Gte(strColumn string, value any) *Engine {
	return e.GreaterEqual(strColumn, indirectValue(value))
}

func (e *Engine) LessThan(strColumn string, value any) *Engine {
	e.And(strColumn+" < ?", indirectValue(value))
	return e
}

// Lt alias of LessThan
func (e *Engine) Lt(strColumn string, value any) *Engine {
	return e.LessThan(strColumn, indirectValue(value))
}

func (e *Engine) LessEqual(strColumn string, value any) *Engine {
	e.And(strColumn+" <= ?", indirectValue(value))
	return e
}

// Lte alias of LessEqual
func (e *Engine) Lte(strColumn string, value any) *Engine {
	return e.LessEqual(strColumn, indirectValue(value))
}

// GteLte greater than equal and less than equal
func (e *Engine) GteLte(strColumn string, value1, value2 any) *Engine {
	e.Gte(strColumn, value1)
	e.Lte(strColumn, value2)
	return e
}

func (e *Engine) IsNULL(strColumn string) *Engine {
	return e.And(strColumn + " is NULL")
}

func (e *Engine) NotNULL(strColumn string) *Engine {
	return e.And(strColumn + " is not NULL")
}

func (e *Engine) jsonExpr(strColumn, strPath string) string {
	switch e.adapterType {
	case types2.AdapterSqlx_Postgres, types2.AdapterSqlx_OpenGauss:
		return fmt.Sprintf("`%s`->>'%s'", strColumn, strPath)
	}
	return fmt.Sprintf("`%s`->'$.%s'", strColumn, strPath)
}

func (e *Engine) JsonEqual(strColumn, strPath string, value any) *Engine {
	return e.And(e.jsonExpr(strColumn, strPath)+" = ?", value)
}

func (e *Engine) JsonGreater(strColumn, strPath string, value any) *Engine {
	return e.And(e.jsonExpr(strColumn, strPath)+" > ?", value)
}

func (e *Engine) JsonLess(strColumn, strPath string, value any) *Engine {
	return e.And(e.jsonExpr(strColumn, strPath)+" < ?", value)
}

func (e *Engine) JsonGreaterEqual(strColumn, strPath string, value any) *Engine {
	return e.And(e.jsonExpr(strColumn, strPath)+" >= ?", value)
}

func (e *Engine) JsonLessEqual(strColumn, strPath string, value any) *Engine {
	return e.And(e.jsonExpr(strColumn, strPath)+" <= ?", value)
}

func (e *Engine) NewID() ID {
	id, err := e.idgen.NextID()
	if err != nil {
		log.Errorf("id gen error: %s", err.Error())
		return 0
	}
	return ID(id)
}

func (e *Engine) ForUpdate() *Engine {
	if e.operType != types2.OperType_Tx {
		log.Panic("this method is only for transaction")
	}
	return e.setForUpdate()
}

func (e *Engine) LockShareMode() *Engine {
	if e.operType != types2.OperType_Tx {
		log.Panic("this method is only for transaction")
	}
	return e.setLockShareMode()
}

func (e *Engine) NewContext(ctx context.Context) context.Context {
	ctx = context.WithValue(ctx, types2.SqlcaContextKey, e)
	return ctx
}

func NewContext(ctx context.Context, e *Engine) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx = context.WithValue(ctx, types2.SqlcaContextKey, e)
	return ctx
}

func FromContext(ctx context.Context) (e *Engine, ok bool) {
	v := ctx.Value(types2.SqlcaContextKey)
	if v == nil {
		return nil, false
	}
	return v.(*Engine), true
}

func NewExpr(query string, args ...any) *types2.Expr {
	return &types2.Expr{
		SQL:  query,
		Vars: args,
	}
}

func (e *Engine) Lock(key string, expiry time.Duration) (unlock func() error, err error) {
	if e.redisClient == nil {
		log.Panic("redis client not set")
	}
	return e.redisClient.BlockLock(key, expiry)
}

func (e *Engine) TryLock(key string, expiry, timeout time.Duration) (unlock func() error, err error) {
	if e.redisClient == nil {
		log.Panic("redis client not set")
	}
	return e.redisClient.TryLock(key, expiry, timeout)
}

func (e *Engine) AutoMigrate(ctx context.Context, cb MigrateAfterCB, models ...any) (err error) {
	if !e.options.AutoMigrate {
		log.Warnf("auto migration is not enable")
		return nil
	}
	var dialector gorm.Dialector
	dialector, err = createDialector(e.adapterType, e.dsn)
	if err != nil {
		return err
	}
	var db *gorm.DB
	db, err = gorm.Open(dialector)
	if err != nil {
		return err
	}
	db.Logger.LogMode(logger.Error)
	err = db.AutoMigrate(models...)
	if err != nil {
		return err
	}
	if cb != nil {
		cb(ctx, e) // callback function after migration
	}
	return nil
}

func (e *Engine) PrepareExec(query string, exec func(stmt *sqlx.Stmt) error) (err error) {
	var stmt *sqlx.Stmt
	stmt, err = e.db.Preparex(query)
	if err != nil {
		return log.Errorf(err.Error())
	}
	defer stmt.Close()
	if err = exec(stmt); err != nil {
		return err
	}
	return nil
}

// Preload 是一个方法，用于预加载关联数据
// 它接收一个查询字符串和可变参数，并返回一个 Engine 指针
// 参数:
//   - query: 查询字符串，用于指定预加载的关联关系
//   - args: 可变参数，用于传递查询所需的参数
//
// 返回值:
//   - *Engine: 返回引擎实例，支持链式调用
//
// 调用内部 addPreload 方法，实现预加载功能
//
//	db.Preload("Orders", "state=?", 1).Query(&users)
func (e *Engine) Preload(query string, args ...any) *Engine {
	return e.addPreload(query, args...)
}

func (e *Engine) GetRedisClient() *redigo.Client {
	return e.redisClient
}

// 调整左右值树(在新建节点前操作，newLeft为新创建的节点的左值，即父节点的右值)
// 该操作必须在插入节点的同一事务中执行，并先锁定父节点，避免并发插入产生重复左右值。
func (e *Engine) ShiftLRV(strTableName string, newLeft int, options ...ShiftOption) (err error) {
	if strTableName == "" {
		return errors.New("table name is empty")
	}
	if newLeft <= 0 {
		return fmt.Errorf("invalid new node left value [%d]", newLeft)
	}
	db := e.clone()
	var opts = &lrvOptions{
		LeftColumn:  "left_val",
		RightColumn: "right_val",
	}
	for _, op := range options {
		op(opts)
	}
	/*
		新节点插入到父节点区间的末尾，left = newLeft, right = newLeft + 1：
		1. 所有 left_val >= newLeft 的节点左值 + 2
		2. 所有 right_val >= newLeft 的节点右值 + 2
		3. 新节点写入 newLeft, newLeft + 1
	*/
	strQuery := fmt.Sprintf(`UPDATE %s SET
		    %s = CASE WHEN %s >= ? THEN %s + 2 ELSE %s END,
		    %s = CASE WHEN %s >= ? THEN %s + 2 ELSE %s END
		WHERE %s >= ? OR %s >= ?;`,
		strTableName,
		opts.LeftColumn, opts.LeftColumn, opts.LeftColumn, opts.LeftColumn,
		opts.RightColumn, opts.RightColumn, opts.RightColumn, opts.RightColumn,
		opts.LeftColumn, opts.RightColumn)

	_, _, err = db.ExecRaw(strQuery, newLeft, newLeft, newLeft, newLeft)
	if err != nil {
		return err
	}
	return nil
}

func (e *Engine) Save(ctx context.Context, models ...any) (err error) {
	var dos []any
	for _, model := range models {
		dos = append(dos, Unwind(model)...)
	}

	return e.TxFuncContext(ctx, func(ctx context.Context, tx *Engine) error {
		for _, do := range dos {
			if _, err = tx.Model(ctx, do).Upsert(); err != nil {
				return err
			}
		}
		return nil
	})
}
