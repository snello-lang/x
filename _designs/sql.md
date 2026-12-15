# `x/sql`: SQL databases

Status: `x/sql`, `x/sql/sqltest` and `x/sql/postgres`, the first driver, built and measured. This note is the packages' design; where building them changed a decision, the section says so and why.

## What it is for

A program that keeps its data in an SQL database: one interface for statements, transactions, batches and a pool of connections, and drivers that speak each database's protocol behind it. `x/sql` is the interface and `x/sql/sqltest` its driver in memory, for the interface's tests and a program's own. Both are written as packages of a program's own: no function without a body, none of the standard library's privileges, no C.

The interface holds to the SQL standard and to the RFCs alone: what one database does its own way is its driver's, and a driver adds it on its own connection type, which the interface reaches without leaving its pool (below). The first driver, `x/sql/postgres`, is in the last section.

The aim is the one Go missed: **one interface that a driver never has to leave to be fast or complete.** A Go program that wants PostgreSQL's speed, its arrays, its batches or its `COPY` sets `database/sql` aside and uses pgx's own interface, and pgx exists in that form because of it. Here the interface costs nothing over a driver's own, and a driver's own features are reached through the same pool, the same connection and the same types.

## The standards

- **SQL,** ISO/IEC 9075:
  - its **predefined types**, which name the driver interface's methods and `Value`'s forms: `BOOLEAN`, the exact numbers `SMALLINT`, `INTEGER`, `BIGINT`, `NUMERIC` and `DECIMAL`, the approximate `REAL`, `DOUBLE PRECISION` and `FLOAT`, `CHARACTER VARYING` (`VARCHAR`), `BINARY VARYING` (`VARBINARY`), `DATE`, `TIME`, `TIMESTAMP`, `TIMESTAMP WITH TIME ZONE`, the two kinds of interval, `INTERVAL YEAR TO MONTH` and `INTERVAL DAY TO SECOND`, and `ARRAY`;
  - its **dynamic parameter marker,** `?`, which marks a statement's arguments, as SQL/CLI (ISO/IEC 9075-3) and the interfaces after it, ODBC and JDBC, mark them;
  - its **transaction statements:** `START TRANSACTION`, with an `ISOLATION LEVEL` of the four it defines and `READ ONLY`; `COMMIT`; `ROLLBACK`; `SAVEPOINT`, `RELEASE SAVEPOINT` and `ROLLBACK TO SAVEPOINT`;
  - **SQLSTATE,** five characters whose first two are a class, which classify every failure, and the **diagnostics area's** condition information: the message text and the schema, table, column and constraint a failure names.
- **JSON,** RFC 8259, through `encoding/json`; **UUID,** RFC 9562, through `x/uuid`, as its text.

## What Go got wrong, and what is done here

| `database/sql` | Its cost | Here |
|---|---|---|
| Values cross the driver boundary as `driver.Value`, an `any` of six types | every column boxed; arrays, JSON, intervals and exact numbers each need a `Scanner` or `Valuer` written around them; pgx's own interface exists to avoid it | the interface is compiled per driver, and values cross as typed calls, `ReadBigInt`, `WriteVarChar`, with nothing boxed (below) |
| `Scan(dest ...any)` picks each conversion when the program runs, `convertAssign` | an allocation per destination and a type switch per value | the conversion is chosen when the program is compiled, from the field's type |
| The pool's defaults: two idle connections, no limit on open ones | under load, connections opened and closed for every burst; with no limit, the server's connections exhausted | a bound on connections and no idle limit below it |
| `DB.Prepare` gives a statement prepared again on each connection it meets, leaked unless closed | a round trip per statement per connection, statements left on the server | no `Prepare`: a driver keeps what it prepares per connection, as pgx, sqlx and Npgsql do |
| A driver's own features are reached through `Conn.Raw(func(driverConn any))` and a type assertion | a database's own features outside the interface, so programs leave it | `DB<C>` knows its driver's connection type, so `conn.Raw()` lends a `mut C`, checked when compiled |
| No batches | one round trip per statement | `Batch`, its statements sent together |
| Cancellation added later as a `context.Context`, every method twice, `Query` and `QueryContext` | two ways to call everything, and a context forgotten is a statement that cannot be cancelled | the task's scope cancels a statement, and `task.Within` gives it a deadline; nothing is passed |
| `Rows`, `Stmt` and `Tx` close by hand | a forgotten `Close` is a connection lost to the pool | each is dropped by scope: rows give their connection back, a transaction rolls back |
| A driver registers itself by name from an `init` | an import for its side effect, a string to name it | the driver is a value given to `Open` |
| NULL through `NullString`, `NullInt64` and the rest | a wrapper type per type | `None` of an option |
| Errors are each driver's own types | no portable way to tell a constraint violation from a lost connection | `Error` classified by SQLSTATE, the standard's, as JDBC does |
| Placeholders are each driver's own, `$1` or `?` | a program's SQL tied to one driver | the standard's `?`, which each driver gives its database in its own form |
| `LastInsertId` | not the standard's, and meaningless on several databases | not offered: a statement that returns what it made is read as a query |

## The bar

**The bar is the fastest driver's own interface, not `database/sql`:** pgx with pgxpool, when the PostgreSQL driver is measured. The interface's part is what it costs between the program and the driver: no allocation of its own for a statement in the steady state, its arguments handed to the driver one typed call each, its rows read where the driver holds them, and the only allocations those of the values the program keeps, a `string` field or the slice `All` returns. Measured against the driver in memory, which isolates that part, and against pgx when the first driver is built.

## How it works

Three decisions carry the design.

1. **The interface is generic over the driver's connection, and compiled per driver.** `DB<C>` is a pool of `C`, the driver's connection type, as Rust's sqlx makes `Pool<DB>`. Every call from the interface into the driver is a direct call, open to inlining. Nothing is looked up when the program runs.
2. **A driver reads and writes typed values, one method per predefined type of the standard.** A trait in Snello requires no generic method, since a trait value calls through a table that cannot hold one, so a driver does not offer `Get<V>()`. It offers what JDBC's `SQLInput` and `SQLOutput`, and ADO.NET's `DbDataReader`, offer: `ReadBigInt()`, `WriteVarChar(ref s)` and the rest. That is the precise boundary: the driver knows its database's forms, and the interface knows the program's types.
3. **The interface maps the program's types onto those calls once, through reflection at compile time.** A struct's fields, options, slices, and the types a program writes its own mapping for are matched in `x/sql`, once, as `encoding/json` matches them. Each driver gets all of it by implementing the typed calls, so no driver writes a mapping, and no two drivers map differently.

## The shape

### Opening

```
db := sql.Open(connector, sql.Settings{MaxConns: 16})     // sql.DB<C>, C the driver's connection
db.Ping()?
```

- **`sql.Open<C: Connection>(connector Connector<C>, settings Settings) DB<C>`** makes the pool, opening no connection, as Go's `sql.OpenDB` and pgxpool's `NewWithConfig` open none. The connector is a trait value, made at the call from the driver's own type, since a value of a type parameter does not become a trait value in Snello. `Ping()` takes a connection and checks it.
- **A connector is a driver in a configuration:** Go's `driver.Connector`, after Go found a string alone could not carry a configuration. A driver parses its source into a configuration the program may change, and the configuration is the connector. The pool keeps it as a trait value and calls it once per new connection, the only call through a table.
- **`DB<C>` is a handle:** a clone is the same pool, so every task holds its own and they share the connections, as `http.Client` is shared. The last handle dropped closes the idle connections.

### Statements

A statement is a chain, as sqlx's `query(…).bind(…)` is: its text, its arguments in order, then what is wanted of its result.

```
affected := db.Exec("update items set price = ? where id = ?").Bind(ref price).Bind(ref id).Run()?

item := db.Query("select id, name, price from items where id = ?").Bind(ref id).One<Item>()?
maybe := db.Query("select … where id = ?").Bind(ref id).Optional<Item>()?   // Item?
items := db.Query("select id, name, price from items").All<Item>()?       // []Item
count := db.Query("select count(*) from items").One<i64>()?

db.Query("select id, name, price from items").Each<Item>(func(item Item) Result<(), sql.Error> {
	…                                                                    // one row at a time
	return Ok(())
})?

conn := db.Conn()?                                                       // a connection held, in sight
for row := range conn.Query("select id, name, price from items").Rows<Item>()? {
	item := row?
	…
}
```

- **A statement is one SQL statement,** its arguments marked with `?`, the standard's dynamic parameter marker; the driver gives it to its database in the database's own form, as pgjdbc turns `?` into PostgreSQL's `$1`. The SQL is otherwise sent as written: no query builder and no ORM.
- **`Exec(text)` … `.Run()`** gives the rows affected, an `i64`, as the database counted them.
- **`Query(text)`** ends in **`One<T>()`**, the first row, the rest read and dropped, so a statement that fails after its first row fails `One`, as Go's `QueryRow` and sqlx's `fetch_one` take it, and `Error` of kind `NoRows` when there is none (SQLSTATE 02000, "no data"); **`Optional<T>()`**, `None` when there is none; **`All<T>()`**, a slice; **`Each<T>(f)`**, which streams: `f` is given each row as a `T`, one at a time, in constant memory, and an `Err` it returns stops the read and is returned, a failure of the program's and not of the connection, which goes back to the pool as it was; **`EachRow(f)`**, the same with each row lent as a `Row`, its text and bytes lent from the driver's buffer with nothing copied.
- **Only what holds a connection gives a stream.** A `Conn` and a `Tx` each hold one, so their queries also end in **`Rows<T>()`**, a stream for a `for` loop whose items are `Result<T, Error>`, so a failure mid-stream is not lost in a separate `Err()` call as Go's is. The rows borrow the connection `mut` while they are read. A `DB` holds no connection, so every statement on it finishes inside the call that ran it, and the connection it took is back in the pool when the call returns. Spring's `JdbcTemplate` with its `RowCallbackHandler`, and pgx's `ForEachRow`, stream the same way, so that a connection cannot escape the call that took it. A program that wants a `for` loop over a stream from the pool takes the connection with `db.Conn()`, and the code shows it holds one, where Go's `Rows` hides it.
- **`Bind(v)`** gives one argument, of any type the mapping below takes, to the driver, which writes it in the form its database takes for that place and refuses one the place cannot hold with an `Error` of kind `Data`, the standard's data exception. Arguments are a chain because Snello passes values of mixed types together only as a tuple, whose elements reflection at compile time does not reach, or as `fmt`'s `...ref any`, which is `fmt`'s alone.
- **On a `DB`, the connection is taken from the pool at `Query` or `Exec`,** and given back when the chain's last step returns.

### Rows onto a type

`T` is a struct or one value.

- **A struct** whose fields the package reaches, its exported fields or every field of a type that lists `Reflect`, as `encoding/json` reaches them, takes each field from the column of its name, compared without regard to ASCII case, since the standard folds an identifier that is not quoted to one case; `@sql.Column("created_at")` names another. A column no field takes, or a field no column fills, is an error of kind `Mapping`, unless the field declares a default, which it takes, as `encoding/json` reads a field missing from its input. Which column goes to which field is worked out once per result, into a table the connection's lease keeps, not once per row.
- **One value,** `One<i64>()`, is the first column of a result that has exactly one. A struct the mapping reads as one value, `uuid.UUID`, a type of package `time`, or one that implements `Decode`, is one value too.
- **NULL is `None`** of an option. NULL into a field that is no option is an error of kind `Mapping` naming the column.
- **An integer** is read through `BIGINT` and written as one: a column of a narrower type into a wider field is read, `INTEGER` into `i64`, and a value too large for its field is an error of kind `Mapping`. **Unsigned integers,** which the standard has none of, are written as `BIGINT`: a `u64` or a `uint` above the largest `BIGINT` is an error of kind `Data`, as pgx refuses a `uint64` above the largest `int64`.

| SQL | Snello | Notes |
|---|---|---|
| `BOOLEAN` | `bool` | |
| `SMALLINT`, `INTEGER`, `BIGINT` | `i8`, `i16`, `i32`, `i64`, `int`, and the unsigned ones | as `BIGINT`, above |
| `REAL`, `DOUBLE PRECISION`, `FLOAT` | `f32`, `f64` | as `DOUBLE PRECISION`; a value too large for an `f32` is an error of kind `Mapping` |
| `NUMERIC`, `DECIMAL` | `sql.Decimal` | its exact text; Snello has no decimal type, and a float would lose digits. In JSON it is a string, as RFC 7493 section 2.2 asks of a number of more precision than a double's, and is read from a string or a number |
| `CHARACTER VARYING`, `CHARACTER` | `string` | |
| `BINARY VARYING`, `BINARY` | `[]byte` | |
| `DATE`, `TIME`, `TIMESTAMP` | `time.PlainDate`, `time.PlainTime`, `time.PlainDateTime` | no zone, as the types have none |
| `TIMESTAMP WITH TIME ZONE` | `time.Time` | read in UTC, since the value is an instant and its zone only how it is shown |
| `INTERVAL YEAR TO MONTH` | `time.Period` | years and months; a period with days is an error of kind `Data`, since the type holds none |
| `INTERVAL DAY TO SECOND` | `time.Duration` | a day of this interval is 24 hours, as the standard fixes it |
| `ARRAY` | `[]E` | of any type above, NULL elements as `[]E?` |
| a UUID, RFC 9562 | `uuid.UUID` | as its text, `f81d4fae-7dec-11d0-a765-00a0c91e6bf6`, which a driver whose database has a type of its own for it converts |
| JSON, RFC 8259 | `sql.JSON<T>` | a `T` as its JSON text, through `encoding/json`, sqlx's `Json<T>` |
| any type | `T?` | NULL as `None` |

**A type of the program's own** maps itself by implementing `sql.Encode` and `sql.Decode`, through a `sql.Value`, a value of one of the standard's types above:

```
struct Email impl sql.Encode, sql.Decode { text string }

func (e ref Email) EncodeSQL() Result<sql.Value, sql.Error> { return Ok(sql.VarChar(e.text.Clone())) }
func Email.DecodeSQL(value sql.Value) Result<Email, sql.Error> {
	return match value {
		sql.VarChar(text) => Ok(Email{text: text}),
		_ => Err(sql.MappingError("an email is text")),
	}
}
```

Those arms come first in the mapping's match on the type, as `json.Marshaler`'s do. A column of a type the standard does not define reaches `Decode` as its `VarChar` text, and a driver exports the types of its own database, as pgjdbc has `PGInterval`.

### Transactions

```
tx := db.Begin()?
tx.Exec("insert into orders (id, total) values (?, ?)").Bind(ref id).Bind(ref total).Run()?
tx.Exec("update stock set count = count - 1 where item = ?").Bind(ref item).Run()?
tx.Commit()?
```

- **`Begin()`** and **`BeginWith(TxOptions{Isolation: sql.Serializable, ReadOnly: true})`**, Go's `TxOptions` with the standard's four levels and `DefaultIsolation`, the database's own, written as the standard's `START TRANSACTION ISOLATION LEVEL SERIALIZABLE, READ ONLY`.
- **`Commit()` and `Rollback()` take the transaction.** One dropped without either is rolled back: its connection is given back with a `ROLLBACK` queued, which runs before the connection's next statement, as sqlx's transaction queues its rollback when dropped. A drop does no I/O, so it costs nothing in a task whose scope is cancelled.
- **A `COMMIT` or `ROLLBACK` that fails keeps the connection,** unless the failure says it was lost: a transaction still open is ended as any left open is, below, so one refused with `40001` is run again on the same connection, with no login. pgx too closes only a connection whose transaction did not end. A `COMMIT` the database answers by rolling back, as it may one of a transaction a statement failed in, is a failure.
- **No statement runs in a transaction another left open,** however it was begun: by `Begin`, by a program's own `START TRANSACTION` on a `Conn` or on the `DB`, or in a batch that failed before its `COMMIT`. The pool calls the driver's `EndTransaction` for every connection given back, and first its `IsClosed`, so that one a failure closed is not kept; pgx's pool closes such a connection, which here is kept, the `ROLLBACK` sent ahead of its next statement in the same write.
- **A statement interrupted on a connection held across statements ends what that connection does:** the next statement on it is refused, so a transaction whose statement was cancelled or timed out commits nothing, and the connection goes to the pool's task to be cancelled.
- **`tx.Begin()`** inside a transaction is a `SAVEPOINT`, released by its `Commit`, rolled back to by its `Rollback` and its drop, as pgx and sqlx nest.
- **`db.BeginFunc(options, body)`** runs `body` in a transaction, commits when it returns `Ok` and rolls back when it returns `Err`, pgx's `BeginFunc`. With `TxOptions.Retries` set, it runs `body` again, up to that many times, after a serialization failure (SQLSTATE 40001), which a transaction at the standard's `SERIALIZABLE` level must be ready to retry, as CockroachDB's `ExecuteTx` does. The default is none.

### Batches

```
batch := sql.NewBatch()
for item := range items {
	batch.Queue("insert into items (id, name) values (?, ?)").Bind(ref item.id).Bind(ref item.name)
}
results := db.SendBatch(batch)?
results.Run()?                                                           // the first statement's rows affected
```

A batch's statements are sent together and answered in order: pgx's `Batch` and its `Queue`, ADO.NET's `DbBatch`, JDBC's `addBatch`. A batch keeps each argument with its type as it is built, so the connection is held only while the batch is sent and read. A batch that fails while it is sent closes its connection, so that none of the statements queued before the failure runs on the connection's next use. Its results are read in order from the `BatchResults`, each statement's as a statement's are, with `Run`, `One`, `Optional` and `All`; what is not read is dropped with it. Whether the statements of a batch run as one transaction is the database's: a program that needs them to queues the standard's `START TRANSACTION` first and `COMMIT` last, statements of the batch like any other.

### A connection of one's own

**`db.Conn()`** takes one connection from the pool until it is dropped, for what lasts a session: a setting, a temporary table, a lock. Go's `sql.Conn`. Its **`Raw()`** lends the driver's connection, `mut C?`, `None` once it was lost, with every method of the driver's own, so a program that needs what only its database has uses it with the pool it already has. Nothing is asserted at run time, since `DB<C>` already says what `C` is.

**A connection given back from `db.Conn()` is reset before another task takes it,** so that no setting, temporary table or lock passes from one task to the next. HikariCP resets the state a program changed on a connection before it pools it again, and Go asks a driver for `driver.SessionResetter` for the same reason. The standard has no statement for it, so it is the driver's `Reset`, queued to run before the connection's next statement. A statement on the `DB` itself changes nothing a session keeps, so a connection it used goes back with no reset.

### Errors

**`sql.Error`** has a `Kind()`, and its `Diagnostics()`, the condition information the standard's diagnostics area holds, each empty when the database gave none: the SQLSTATE `Code()`, the `MessageText()`, and the `Schema()`, `Table()`, `Column()` and `Constraint()` the failure names. The kind follows the code's class, as the standard groups the codes and JDBC 4 divides `SQLException` by them; a driver makes its failures with `ErrorOf(kind, diagnostics)`, the kind of a code of its own database's its own, or with `DatabaseError(code, message)`.

**An `Error` is two words,** its kind and its diagnostics in an owned pointer, made only when a failure happens. Every call between the interface and a driver returns a `Result`, so the error's size is paid on the path that succeeds: with the diagnostics inline, about 150 bytes, a row of `EachRow` cost four times what it costs now. Rust's clippy flags an error type above 128 bytes in a `Result` for this reason (`result_large_err`), and sqlx keeps its database errors boxed. Building the package changed this: the first design had the diagnostics as the error's fields.

| Kind | SQLSTATE | |
|---|---|---|
| `NoRows` | 02000, no data | `One` found no row |
| `ConnectionLost` | class 08, connection exception, and a lost socket | the statement may not have run |
| `Data` | class 22, data exception | a value out of range, a division by zero, an argument its place cannot hold |
| `Integrity` | class 23 and 40002, integrity constraint violation | a key, unique, foreign or check constraint; `Constraint` names it |
| `Authorization` | class 28, invalid authorization specification | the login refused |
| `Serialization` | 40001, serialization failure | retry the transaction |
| `Syntax` | class 42, syntax error or access rule violation | a mistake in the statement, a missing table or column, a denied privilege |
| `Cancelled` | none | the task's scope was cancelled |
| `TimedOut` | none | a deadline from `task.Within` or `AcquireTimeout` |
| `Mapping` | none | a column and a field that do not meet, NULL into a field that is no option, a value too large for its field |
| `Other` | any other | |

### Cancellation and deadlines

A statement is cancelled with its task's scope and stops at a `task.Within` deadline, since every socket call does: nothing is passed. The driver then makes the database stop as well, through its `Cancel`, by whatever way its database has: a request on a second connection, a signal on the same one, a statement from another session. A task whose scope is cancelled can wait for nothing, so the pool keeps one task of its own, started by `Open`, and the cancelled task's lease sends it the connection over a channel with room for every connection, a send that does not wait, as Snello's tasks hand work that must outlive its scope to a task started outside it. The pool's task calls `Cancel`, closes the connection, and only then frees its slot, so that no more connections are open or waiting to be cancelled than `MaxConns`, and the channel, with room for `MaxConns`, always has room; the task shares the pool's guarded state for it, and not the pool, so the pool still goes with its last handle. The cancelled task returns at once with `Cancelled` or `TimedOut`. The channel ends when the last handle of the pool goes, and the task with it. Since that task is in the scope of the task that called `Open`, a pool is opened where it will live, in `main` or a server's own task, never inside a request's.

That task is the cost of cancelling on the server. pgx by default does without one: it closes a cancelled statement's connection, and the server stops the statement when it next writes to the closed socket, so a long statement runs on until then. The cancel is kept because it stops the work on the server at once.

### The pool

| Setting | Default | Follows |
|---|---|---|
| `MaxConns` | the larger of 4 and the cores | pgxpool |
| `MaxConnLifetime` | 1 hour, each less up to 2.5% at random so they do not end together | pgxpool's lifetime, HikariCP's variance |
| `MaxConnIdleTime` | 30 minutes | pgxpool |
| `AcquireTimeout` | 30 seconds | HikariCP's `connectionTimeout`: a pool that waits forever is a common failure of pools without a limit |

- **One lock, as Go's `database/sql` keeps one:** it guards the idle connections, a stack that gives the most recently used first, so the warm ones are reused and the rest age out; the count of connections open; and the statements waiting, first come first served. A statement that finds no idle connection and `MaxConns` open waits on a channel of its own, made then; a connection given back, or the slot of one closed, is handed to the first waiter directly. The first design took a slot from a semaphore as well, as pgxpool's puddle does; counting under the lock costs one lock fewer per statement.
- **Each connection lives in one entry,** with when it was opened, since when it is idle, its lifetime and the table its statements map rows with, held in an owned pointer made when it opens, as Go keeps a `*driverConn` and HikariCP a `PoolEntry`. It moves between the pool and its statements as one word, whatever the driver's connection holds; held by value, every move copied the connection, which the measurements showed costing more than the statement.
- **A statement on a `DB` reads the clock once,** when it takes a connection, and gives it back with that reading, as Go's pool reads it once, when a connection comes back: the connection's idle time is counted from when it was taken, longer by one statement than it was, which brings a sweep or an `Alive` check that much early and nothing else. A `Tx`, a `Conn` and a batch's results, which hold a connection across statements, read the clock when they give it back, so a connection held for minutes is not taken for one idle as long.
- **A statement on a `DB` borrows the pool;** a `Tx`, a `Conn` and a batch's results, which outlive the call that made them, hold a handle on it. A statement so counts no reference.
- **Expired and long-idle connections are closed when a connection is taken or given back,** as `x/http`'s client pool does, with no task of its own for it.
- **A connection idle for more than 500 ms is checked before it is used,** HikariCP's `aliveBypassWindowMs`, by the driver's `Alive`, which answers from what the database has sent already, as go-sql-driver/mysql checks a connection by a read that does not wait. No round trip.
- **A connection comes back as it left:** results not read are dropped by its next statement, and a rollback or a reset it owes runs before that statement.
- **`db.Stats()`**: connections open, idle and in use, acquisitions that waited and how long in total, as Go's `DBStats` and pgxpool's `Stat`.
- **A `Tracer`** is a trait value a handle is made with, `db.WithTracer(tracer)`, called at a statement's start with its text and at its end with its duration, its rows and its error, so a program may log it through `x/log` or record OpenTelemetry's database spans. With none, a statement carries one word for it, reads no clock for it and allocates nothing. The first design put it among the settings, which a trait value cannot be, as a field's default is a constant.

## The driver interface

A driver implements two traits, `Connection`, which refines `Writer`, and `Connector`. Their methods are all a driver needs, and the interface uses nothing else.

```
trait Writer: Send {
	func (w mut Self) WriteNull() Result<(), Error>
	func (w mut Self) WriteBoolean(value bool) Result<(), Error>
	func (w mut Self) WriteBigInt(value i64) Result<(), Error>
	func (w mut Self) WriteDouble(value f64) Result<(), Error>
	func (w mut Self) WriteNumeric(value ref string) Result<(), Error>
	func (w mut Self) WriteVarChar(value ref string) Result<(), Error>
	func (w mut Self) WriteVarBinary(value ref []byte) Result<(), Error>
	func (w mut Self) WriteDate(value time.PlainDate) Result<(), Error>
	func (w mut Self) WriteTime(value time.PlainTime) Result<(), Error>
	func (w mut Self) WriteTimestamp(value time.PlainDateTime) Result<(), Error>
	func (w mut Self) WriteTimestampWithTimeZone(value time.Time) Result<(), Error>
	func (w mut Self) WriteIntervalYearToMonth(months i64) Result<(), Error>
	func (w mut Self) WriteIntervalDayToSecond(value time.Duration) Result<(), Error>
	func (w mut Self) BeginArray(length int) Result<(), Error>
	func (w mut Self) EndArray() Result<(), Error>
}

trait Connection: Writer {
	// Statements, queued and sent together.
	func (c mut Self) Statement(text ref string) Result<(), Error>
	func (c mut Self) Execute() Result<(), Error>
	func (c mut Self) Send() Result<(), Error>

	// The results, in the order of the statements.
	func (c mut Self) NextResult() Result<bool, Error>
	func (c ref Self) Columns() int
	func (c ref Self) ColumnName(index int) ref string
	func (c ref Self) ColumnTypeName(index int) ref string
	func (c mut Self) NextRow() Result<bool, Error>
	func (c ref Self) RowsAffected() i64?
	func (c mut Self) Column(index int) Result<(), Error>      // read column index of the row next
	func (c mut Self) IsNull() bool
	func (c mut Self) ReadBoolean() Result<bool, Error>
	…                                                         // one Read for each Write
	func (c mut Self) ReadVarChar() Result<ref string, Error>  // lent from the driver's buffer
	func (c mut Self) ReadValue() Result<Value, Error>
	func (c mut Self) ReadArray() Result<int, Error>
	func (c mut Self) ReadArrayEnd() Result<(), Error>

	// The connection's own care.
	func (c mut Self) Defer(text ref string)                   // a statement to run before the next one
	func (c mut Self) EndTransaction()                         // a transaction left open rolled back before the next one
	func (c mut Self) Reset()                                  // the session's state undone before the next one
	func (c ref Self) IsClosed() bool                          // whether the driver knows it is lost
	func (c mut Self) Alive() bool                             // answers from what the database has sent
	func (c mut Self) Cancel()                                 // the running statement stopped, from the pool's task
}

trait Connector<C>: Send {
	func (c ref Self) Connect() Result<C, Error>
}
```

- **Writing and reading are sequential,** as JDBC's `SQLOutput` and `SQLInput` are: an array is its begin, its elements and its end, so the mapping writes and reads any depth of `[]E` without the driver knowing the program's types.
- **A value is written in the form the database takes for its place.** A driver whose database describes a statement's parameter types writes each value as its place's type, or refuses it with `Data`; one whose database does not writes it as its own type. Until `Send`, a driver may keep the values and write them then.
- **Statements are queued, then sent:** `Execute` queues a statement and `Send` sends the queue. A single statement is a queue of one, so a driver for a database that takes one statement at a time sends at each `Execute` and loses nothing a single statement needs. `Statement` first reads and drops whatever is left of the results before it.
- **What is read is lent:** `ReadVarChar`, `ReadVarBinary` and `ReadNumeric` lend the driver's buffer until the next read, so a `Row` and `EachRow` copy nothing, and a `string` field copies once, from the buffer into the string. Integers are read with `ReadBigInt` and floats with `ReadDouble`, whatever their width in the column.
- **`ReadValue`** reads a column in the form of `Value` its type has, and a type the standard does not define as its `VarChar` text: what `Decode` is given. **`IsNull`** answers without moving: NULL is read, and moved past, with `ReadValue`, which gives `Null`, so a NULL element of an array is passed as any element is. A `Value` field takes NULL as `Null`.
- **`Defer`, `EndTransaction`, `Reset` and a drop do no I/O,** so a value dropped in a cancelled task queues what it owes and the next statement settles it. Whether a transaction is open may be known only once the results before it are read, so a driver decides `EndTransaction` then.
- **A driver adds methods of its own** on its connection type, reached through `Raw()`. For one that loads rows in bulk, **`sql.Columns<T>()`** names the columns a row of `T` fills, its fields' names or those `sql.Column` gives, and **`sql.WriteRow(writer, row)`** writes the row's fields to its `Writer` in that order, each as `Bind` writes a value.

## `x/sql/sqltest`

**A driver in memory,** scripted with the result each statement gives and recording the arguments each was given, so that `x/sql`'s own tests, and a program's tests of its functions written over `sql.DB<C>`, run without a database. Go programs reach for go-sqlmock, from outside the standard library, for this.

- **`sqltest.New()`** gives a `Script`, a handle the test and its connections share; **`script.On(text, response)`** sets the response for a statement's text: **`Rows(columns, rows)`**, each row a `Cell` for each column, `Of(value)` of an `sql.Value` or `ArrayOf(cells)`; **`Affected(count)`**; **`Fail(error)`**; or **`Wait()`**, a statement that runs until its task is cancelled. **`script.Connector()`** is the connector `sql.Open` takes. A statement nothing is scripted for fails with `Syntax`, as a database refuses a statement it cannot read.
- **What ran is recorded:** **`Ran()`**, each statement's text and its arguments as cells; **`Deferred()`**, the statements queued before the next one, as they ran; **`Resets()`**, **`Cancels()`**, **`Opened()`** and **`Closed()`**, for a test to read back.
- **What a test needs to make happen:** **`Kill()`** makes the connections open no longer alive, as a database that restarted leaves them; **`Refuse(failure)`** makes the connector fail, and `Refuse(None)` open again.

**A conformance suite,** `TestDriver(connector, dialect)`, runs every behaviour this note gives a driver against a driver and its database, in standard SQL, and returns what failed; it came with the first driver, which is what it can be checked against: in memory it would check only its own script.

## Not in this version

- **Several statements in one text,** a migration's script: the standard's statement is one, and a database that takes several does so its own way, which its driver may offer through `Raw()`, as PostgreSQL's does with `ExecuteScript`, below.
- **Migrations of a schema,** which golang-migrate and sqlx's `migrate` give: a library of its own over `x/sql`.
- **Named parameters,** pgx's `NamedArgs`, `@id`: the standard marks a parameter with `?`.
- **`TIME WITH TIME ZONE`, `MULTISET`, `ROW`, `XML` and user-defined types:** read as text through `Decode`, or through a driver's own types.

## Memory safe, no collector

- **Every value has one owner.** A `DB` handle shares the pool through an `Arc`. A connection's entry is owned by the pool's stack, then by the lease a statement, a `Tx`, a `Conn` or a batch's results holds, which gives it back when it is dropped. A statement on a `DB` borrows the pool for its call, so it cannot outlive the handle it came from.
- **What is lent is lent from the driver,** and the borrow checker holds it there: a `Row` and every `ReadVarChar` borrow the connection until the next read, so no text outlives the buffer it lies in. A struct mapped from a row owns its fields, copied from the buffer, since reflection at compile time takes no type that holds a borrow.
- **A connection is held by one thing at a time, in sight.** A statement on a `DB` holds its lease for the call alone. `Rows<C, T>` comes only from a `Conn` or a `Tx` and borrows its connection `mut`, so the transaction cannot run another statement while they are read. There is one kind of rows, holding one kind of borrow.
- **Drops do no I/O.** A transaction dropped, rows dropped early and a batch left unread queue what they owe on their connection, and its next statement settles it.
- **No panic:** every failure is a `Result`, as the standard library's are.

## Gaps in the core

None the design needs. It is built on Snello as it is: a trait requires no generic method, so a driver offers one typed method per predefined type of the standard, as JDBC and ADO.NET do; and only what holds a connection gives a stream, so rows hold one kind of borrow.

Two things the code met, each written around where it was met and recorded here, for Snello's repository to weigh:
- **A variant named inside an option's pattern, on a borrowed option,** `Some(sql.VarChar(text))` matched on a `ref sql.Value?`, is refused, `Null is not a variant of ref sql.Value`, and so is the bare `Some(VarChar(text))`, where the same variant matched at the top of a `match` on the borrowed value is taken. `sqltest` reads a cell's value first and matches it at the top.
- **A value that borrows another and implements `Drop`, taken by a method that consumes it,** `inner.Commit()` with `inner` a savepoint of `outer`, still holds `outer` borrowed to the end of its block, `outer is borrowed by inner, used when inner is dropped`, though `Commit` took it. The test that nests savepoints ends `inner` in a block of its own.

## Where this departs from the issue

- **The interface follows the SQL standard and the RFCs alone,** and PostgreSQL's driver comes in a change of its own, after it.
- **`?` marks a parameter,** the standard's dynamic parameter marker, where the issue left placeholders to the driver.
- **No `Prepare`.** A driver keeps what it prepares per connection, as pgx, sqlx and Npgsql do. Go's `DB.Prepare` is one of its mistakes: a statement prepared again per connection, and leaked unless closed.
- **`sql.Open(connector, settings)`, not `sql.Open(driver, source)`.** A driver parses its source once into a configuration the program may change, the lesson of Go's `driver.Connector`.
- **Arguments by `Bind`, not a list after the text,** since Snello passes values of mixed types only as a tuple, which reflection at compile time does not reach.
- **A field no column fills takes its default when it declares one,** as `encoding/json` reads a field.
- **A stream from a `DB` is `Each`;** `Rows` comes from a `Conn` or a `Tx`, which hold the connection it reads.
- **Added:** `Batch`, `BeginFunc`, `Each` and `EachRow`, `Conn` with `Raw` and its reset, the `Tracer`, `Stats` and `sqltest`. Each answers a row of the table above.

## Tests

- **The interface against `sqltest`'s driver:** the pool, its limits, its sweeps and its waits; the chain; each mapping both ways and each refusal; NULL; arrays; transactions, savepoints, `BeginFunc` and its retries, and the rollback a drop owes; batches; `Conn`, its `Raw` and its reset; a column and a field left unmatched; the tracer and the stats.
- **A statement cancelled by its scope and by a deadline,** the connection handed to the pool's task and cancelled there.
- **`sqltest`'s own tests,** of its script and what it records.

## Measured

What the interface costs between a program and a driver, against Go's `database/sql`, through a driver that holds its rows in memory and does nothing else, written for each (`sql/bench/snello` and `sql/bench/go`, `make bench BENCHED=sql`). Go's driver implements `QueryerContext` and `ExecerContext`, so `database/sql` prepares no statement. Against PostgreSQL itself, through the first driver, in the last section.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1, in the Linux container of Snello's development image (Linux 7.0.14, eight cores); Snello at e85b925 with clang 19.1.7, and Go 1.27.2; three runs each, every one within 5% of the others.

| Row | `x/sql` | Go's `database/sql` |
|---|---|---|
| `One`, a row by its key into a struct of four fields | 166 ns, 2 allocs, 21 B | 488 ns, 9 allocs, 440 B |
| `Exec`, a statement of two arguments | 132 ns, 0 allocs | 192 ns, 2 allocs, 112 B |
| `All`, 1,000 rows into structs | 56.3 µs, 2,009 allocs, 168 KB | 146.4 µs, 2,228 allocs, 197 KB |
| `EachRow`, 1,000 rows lent, a number and a text's length of each | 2.8 µs, 0 allocs | 109.1 µs, 1,224 allocs, 10 KB |

Every row is ahead. The two allocations of `One` are the row's string and its `Decimal`, which the struct keeps.

**What building it changed.** The first pool cost a statement 866 ns of `Exec`; each change was measured alone and kept for what it gave: reading the clock once per statement where it read five times; an `Error` of two words where its fields made every `Result` 150 bytes; each connection in one boxed entry where every move copied it; no semaphore beside the lock; and a statement that borrows the pool where it counted a reference. `All` was 49.6 µs before the connection moved into its entry, since the benchmarks' driver, which does nothing, then lost its counters to memory; a driver that reads a socket's buffer reads memory either way.

## `x/sql/postgres`

Status: built, tested against PostgreSQL 14 to 18, and measured.

PostgreSQL's frontend/backend protocol, version 3.0, spoken in Snello, with no C and no client library beneath it. It implements `sql.Connection` and `sql.Connector`, and adds what PostgreSQL does its own way, notifications and `COPY`, on its own `Conn`, reached through `Raw()`. No TLS.

### The standards

- **The protocol,** PostgreSQL's documentation, chapter "Frontend/Backend Protocol": the startup and its parameters, the extended query protocol (`Parse`, `Bind`, `Describe`, `Execute`, `Sync`, `Close`), pipelining, the `COPY` sub-protocol, the messages a server sends at any time (`NotificationResponse`, `NoticeResponse`, `ParameterStatus`), `CancelRequest`, and `ErrorResponse`'s fields. Version 3.0, which every server since 7.4 speaks, PostgreSQL 18's included beside its 3.2; a `NegotiateProtocolVersion` is refused with its reason.
- **The logins:** SCRAM-SHA-256, RFC 5802 and RFC 7677, the default since PostgreSQL 14, over SHA-256 (FIPS 180-4), HMAC (RFC 2104) and PBKDF2 (RFC 8018), the password prepared by SASLprep (RFC 4013: its mapping, then NFKC through `unicode/norm`, then its prohibited characters), and used as given when SASLprep refuses it, as the server does; MD5, the answer PostgreSQL's protocol defines over RFC 1321's digest, for a role whose password is still kept so; a cleartext password; and trust.
- **The binary formats** of PostgreSQL's types, as its `send` and `recv` functions write them, and their text, as its output functions write it; **the lexical structure** of SQL (section 4.1), which `?` is found by.
- **Connection strings** as PostgreSQL's documentation defines them: "Connection Strings", "Parameter Key Words", "Environment Variables", "The Password File" and "The Connection Service File".

### Opening

```
config := postgres.ParseConfig("postgres://app@db1:5432,db2:5432/shop?target_session_attrs=read-write")?
config.Password = secret
db := sql.Open(config, sql.Settings{})     // sql.DB<postgres.Conn>
```

- **`ParseConfig(source)`** reads either form, the URI, `postgres://user:password@host:port/database?keyword=value` through `x/url`, or keywords and values, `host=/var/run/postgresql dbname=shop`, into a `Config` the program may change: `Host`, `HostAddr`, `Port`, `Fallbacks`, `LoadBalanceHosts`, `Database`, `User`, `Password`, `ApplicationName`, `ConnectTimeout`, `KeepAlive`, `RequireAuth`, `TargetSessionAttrs`, `StatementCache`, `RuntimeParams` and `Notices`. What the string leaves out comes from the service it or `PGSERVICE` names in the service file, `PGSERVICEFILE` or `~/.pg_service.conf`, then `pg_service.conf` in `PGSYSCONFDIR`; then from the `PG` environment variables; then from the defaults: port 5432, the user's login name for the user and the database. The password file, `PGPASSFILE` or `~/.pgpass`, is read when a server asks for a password none gave, and one that others may read is a failure that says to make it `0600`. A malformed URI's failure says what is wrong and repeats no part of it, since it may hold a password; a user, a database or a setting that holds a zero byte, which would end it in the startup message and begin another, is refused before the dial.
- **Every keyword PostgreSQL documents is read.** One the driver uses sets its field; one of TLS or GSSAPI is passed over while no TLS is asked for; one that asks for what the driver does not do, `sslmode=require` and the `verify-` modes, `requiressl=1`, `channel_binding=require`, `gssencmode=require`, `replication`, `requirepeer`, a protocol other than 3.0, is refused by its name; a value no kind of its keyword takes is refused. Any other keyword, `options` among them, is a setting the startup message gives the server: `search_path=app`.
- **A host that begins with `/`** is the directory of a Unix socket, `.s.PGSQL.<port>` in it. With no host, the driver looks for the socket in `/var/run/postgresql`, `/private/tmp` and `/tmp`, and takes `localhost` after them. `hostaddr` is dialed in place of the host, which still names the server to the password file.
- **Several hosts,** `host=db1,db2` or `postgres://db1:5432,db2:5433/shop`, an IPv6 address in brackets, are tried in order, in a random order with `load_balance_hosts=random`. Each host pairs with the port and the address at its place; one port serves every host, and an empty entry takes the default. The password file is read for each. A host that fails, or is not of the kind `target_session_attrs` asks for, passes the connection to the next, and when none takes it the failure tells of each.
- **`target_session_attrs`:** `read-write` and `read-only` read `transaction_read_only`, `primary` and `standby` read `pg_is_in_recovery()`, once logged in; `prefer-standby` tries every host for a standby, then every host for any; `any` checks nothing.
- **`require_auth`:** the logins taken, `scram-sha-256,password`, or those refused, `!password,!md5`; a login the server asks for that it does not take is refused before anything is sent for it, and `none` refuses a server that asks for no password.
- **`connect_timeout`** bounds the whole connection to a host, the dial, the login and the check of the server's kind, not the dial alone. **`keepalives`** and **`keepalives_idle`**: a TCP connection's first probe after 15 seconds idle by default, so a server gone without a word is found within a minute, where the system's own default waits two hours.
- **`Config` implements `sql.Connector<Conn>`.** `Connect` dials, sends the startup message, `user`, `database`, `application_name`, `client_encoding` set to `UTF8` and the settings, answers the login, reads the server's parameters and the key `CancelRequest` needs, up to `ReadyForQuery`, and checks the server's kind.

### Statements

- **A write that fails loses the connection,** whatever stopped it, a cancelled task or a deadline among them, since the server may have half a message.
- **`?` becomes `$1`, `$2`, …,** found by PostgreSQL's lexical rules: not inside a string, `'…'` with `''` in it, `E'…'` with backslash escapes, a dollar-quoted `$tag$…$tag$`, a quoted identifier `"…"`, or a comment, `--` to the end of the line or a nested `/* … */`. `??` is a `?` written, for jsonb's operators `?`, `?|` and `?&`. The translation is cached with the statement.
- **A value never enters a statement's text.** It travels in `Bind`, apart from the text the server has parsed, so no value can change what a statement does. The names the driver writes into a statement itself, a channel's, a table's and its columns', are quoted as identifiers, each `"` in them doubled.
- **Statements are prepared once per connection and cached,** by `default_query_exec_mode`'s first mode, `cache_statement`: a text the connection has not met is sent as `Parse` under a name of its own and `Describe`; after that it is `Bind` and `Execute` alone, one round trip a statement. The cache keeps 512 statements by least recent use, a statement in a pipeline pinned, and one it evicts is closed by a `Close` sent in the next write. `cache_describe` keeps each statement's description and parses it unnamed with every run, for a server behind a pooler that keeps no prepared statement, and describes a statement again after it fails, since a changed schema may have made its description stale; `describe_exec` describes every statement.
- **A pipeline is the `sql.Connection` queue:** `Execute` appends `Bind` and `Execute` to the output, `Send` appends one `Sync` and writes it in one write, so a batch of statements the cache holds is one round trip. `Send` sends every statement, so all of them run whether or not their results are read. A statement the cache does not hold is described once those before it have run, their results kept in memory, so a batch that creates a table and then fills it runs as written; one that cannot be sent, for its text or an argument, fails at its own turn, and those after it do not run. A server whose results are not read stops reading what is sent to it, so a pipeline longer than 8 KiB is written with what the server answers read each time the write stalls, as pgx reads in the background while it writes; only written, it would wait for the server and the server for it, for ever.
- **A statement the schema changed under** fails with `0A000` ("cached plan must not change result type"), and one a pooler discarded with `26000`: either is forgotten by the cache, and the failure is returned for the program to run again. A row of another number of columns than its cached description fails with `0A000` in the same way.
- **Results not read** are read and dropped up to their `ReadyForQuery` by the next `Statement`. **`Defer`** writes its statement as a simple `Query` ahead of the next one, in the same write, its answer read and dropped, a failure written to `Config.Notices`. **`Reset`** defers what `DISCARD ALL` does, as PostgreSQL's documentation lists it, but its two that drop the cache of statements: `CLOSE ALL; SET SESSION AUTHORIZATION DEFAULT; RESET ALL; UNLISTEN *; SELECT pg_advisory_unlock_all(); DISCARD TEMP; DISCARD SEQUENCES`. A reset that fails, past a `statement_timeout` the connection string sets, loses the connection, since the session is still what its last user made it.
- **`EndTransaction`** goes by the transaction status each `ReadyForQuery` gives: a `ROLLBACK` is written ahead of the next statement only when the last one read says the session is in a transaction, so a connection given back outside one costs nothing. A `COMMIT` answered with the tag `ROLLBACK`, which the server gives one of a failed transaction with no error, fails with `25P02`.
- **`Alive`** reads the messages the server has sent until a deadline of 100 µs passes, since a read whose deadline has passed takes nothing even with bytes waiting: nothing to read is alive; an end, or a `FATAL` `ErrorResponse` such as `57P01` (an administrator's shutdown), is not; a setting, a notice or a notification is read and the answer is alive.
- **`Cancel`** opens a connection to the same host and port, or socket, sends `CancelRequest` with the key the server gave at the login, and closes both. It gives up after `connect_timeout`, or 10 seconds where none is set, since the pool's task has other connections to cancel.

### Types

Each parameter is written, and each column asked for, in binary where the driver has the type's binary form, and in text otherwise: PostgreSQL lets `Bind` choose the format per parameter and per column.

| PostgreSQL | Format | Read with, written from |
|---|---|---|
| `bool` | binary | `Boolean` |
| `int2`, `int4`, `int8` | binary | `BigInt`, a value too large for the parameter's type an error of kind `Data`, as PostgreSQL's `22003` |
| `oid`, `xid`, `cid`, `xid8` | binary | `BigInt`, unsigned: 32 bits, and 64 for `xid8` |
| `float4`, `float8` | binary | `Double` |
| `numeric` | binary | `Numeric`, exact; `BigInt` for a whole number that fits, `Double` for any |
| `text`, `varchar`, `bpchar`, `name` | binary, its bytes | `VarChar`, lent from the row |
| `bytea` | binary | `VarBinary`, lent from the row |
| `date`, `time`, `timestamp` | binary | `Date`, `Time`, `Timestamp`, from days and microseconds since 2000-01-01 |
| `timestamptz` | binary | `TimestampWithTimeZone`, an instant, whatever the session's time zone |
| `interval` | binary | `IntervalYearToMonth` when it holds months alone, `IntervalDayToSecond`, read as a value, when it holds time alone; one that holds days, which are not always 24 hours, or months and time, is read as a value as its ISO 8601 text, `P1M2DT3S`, through `VarChar` or `Decode`, PostgreSQL's interval being no standard one. `ReadIntervalDayToSecond` takes days as 24 hours. Its text, ISO 8601's or PostgreSQL's, is written in binary |
| `uuid` | binary | `VarChar`, its 36 characters, as the interface takes a UUID |
| `json`, `jsonb` | binary | `VarChar`, for `sql.JSON<T>` |
| arrays of the types above | binary | the interface's arrays, one dimension or several, rectangular; read as a value, its text, as the server writes an array's |
| any other type: `regclass` and its kin, an enum, `inet`, a range | text | `VarChar`, its text; written from `VarChar`, which PostgreSQL parses as it parses a literal, or from a number |

**A domain's column travels as its base type,** which the server gives for it. **A value that travels as text is read as the type a program asks for,** as `regclass` reads as its name or its number, and an element of an array of a domain as its base type: an integer, a float, `t` or `f`, a numeric, `bytea`'s hex form, a date, a time or a timestamp in the ISO `DateStyle`, the server's default, which the driver checks before it reads one, and an interval in the `postgres` or `iso_8601` `IntervalStyle`. **An array of a type of text** is read from its text, `{1,"a b",NULL}`, its quoted elements and escapes undone: the driver turns it into the binary form an array's reads walk, past the bytes it has read, where only the next message's read reaches, so its elements are read as any array's are.

`infinity` and `-infinity` of a date or a timestamp are an error of kind `Mapping`, since `time` has no such value. `postgres.Interval`, months, days and microseconds as PostgreSQL keeps them, implements `Encode` and `Decode` for a program that wants PostgreSQL's interval whole.

### Notifications

```
var raw = conn.Raw()?
raw.Listen("orders")?
db.Exec("SELECT pg_notify(?, ?)").Bind("orders").Bind(ref payload).Run()?
match raw.WaitForNotification(5 * time.Second)? {
	Some(notification) => handle(ref notification.Payload),
	None => {},                                        // none came in five seconds
}
```

- **`Listen(channel)` and `Unlisten(channel)`** run `LISTEN` and `UNLISTEN`, the channel quoted as an identifier. `NOTIFY` is a statement like any other, `pg_notify(?, ?)` taking its channel and payload as arguments.
- **A notification is kept, never dropped:** one the server sends while a statement's results are read is queued on the connection, in the order it came, for the next wait.
- **`WaitForNotification(timeout)`** returns a queued `Notification`, its `ProcessID`, `Channel` and `Payload`, or waits for the next, at most `timeout`, and as long as the task does for 0. A wait that runs out returns `None` and leaves the connection as it was; what is left of the results of the statements sent is read and dropped first.
- **A connection given back to the pool listens no more:** its reset runs `UNLISTEN *`, and the notifications received up to the reset's answer are dropped with it, so the next to hold the connection never meets them.

### `COPY`

```
loaded := raw.CopyFrom("items", ref items)?                                     // typed rows, binary
loaded := raw.CopyFromReader("COPY items FROM STDIN (FORMAT csv, HEADER)", mut file)?
written := raw.CopyTo("COPY items TO STDOUT (FORMAT csv, HEADER)", mut out)?
```

- **`CopyFrom<T>(table, rows)`** loads a slice of the program's type in `COPY`'s binary format: each row's fields go to the columns `sql.Columns<T>()` names, each written as `Bind` writes a value, through `sql.WriteRow`, the mapping a driver that loads rows in bulk shares. The columns' types come from describing an `INSERT` of them, whose parameters are the columns, so every value is written in its column's binary form by the encoders statements use. The rows travel as one stream, in messages of 64 KiB, with no statement for each, and as one statement: a row the server or the mapping refuses ends the `COPY` with `CopyFail` and leaves the table as it was. The table's and the columns' names are folded to lower case, as PostgreSQL folds a name written bare, and quoted; `schema.table` names a schema's table. A column of a type the driver has no binary form for is refused before anything is sent.
- **`CopyFromReader(statement, reader)`** gives the server what an `io.Reader` holds as the data of a `COPY … FROM STDIN`, in the format the statement names, text, CSV or binary, and loads any column type; a failure of the reader ends the `COPY` and the table is as it was. **`CopyTo(statement, writer)`** writes the data of a `COPY … TO STDOUT` to an `io.Writer`. Each returns the rows the server counted, and refuses a statement that is not a `COPY` of its direction, read to its end so the connection stays usable.

### Errors

An `ErrorResponse` becomes an `sql.Error`, its `Kind` read by `sql.KindOf` from the code, and from PostgreSQL's own codes for what the standard leaves to it: `40P01`, a deadlock, `Serialization`; `57014`, a statement cancelled, `Cancelled`; `57P01`, `57P02` and `57P03`, a server shutting down or not yet up, `ConnectionLost`. Its fields fill the diagnostics: `C` the code, `M` the message, `s` the schema, `t` the table, `c` the column, `n` the constraint. `D` and `H`, PostgreSQL's detail and hint, follow the message on lines of their own, `DETAIL:` and `HINT:`. A `FATAL` error closes the connection, `ConnectionLost`. A `NoticeResponse` goes to `Config.Notices`, an `x/log` logger, when one is given.

### Scripts

```
affected := raw.ExecuteScript(ref script)?
```

**`ExecuteScript(text)`**, named after Python's `sqlite3`'s `executescript`, runs a text of several statements, a migration's file, which the extended query refuses: PostgreSQL's simple query, which it runs as one transaction unless the text has its own `BEGIN`. It returns the rows each statement affected, or the first failure, with what the text did undone. The server splits the statements, so a `;` in a string, a comment or a function's body is its to read. The text takes no arguments: a value has no way into it but by the program's own hand, and a statement with one is `Exec`'s. A `COPY` from the program fails the text; the data of one to the program is dropped, as rows are. It keeps no record of which scripts have run: that is a table of the program's.

### The connection's memory

- **One buffer to read into,** 8 KiB to start, grown to the largest message and kept: a `DataRow` is read where it lies and its values lent from it, so a row costs no allocation and a text is copied only into a field that keeps it. An array read from its text is laid out past the bytes read, in the same buffer.
- **One buffer to write into,** each pipeline one write, and each 64 KiB of a `COPY`'s rows one message.
- **What a server or a program can make it take is bounded:** a message is at most 1 GiB less two bytes either way, PostgreSQL's own limit, so a length never wraps and one statement is never read as several; the input grows by doubling as bytes come, so a length alone takes no memory; SCRAM's iterations are at most 10 million, asked for once; an array's dimensions hold no more elements than its bytes; and a row, an array or a length that does not hold together is a failure of kind `ConnectionLost` or `Mapping`, never a stop.
- **The statement cache** holds each statement's name, its translated text, its parameter types and its columns' types and formats, so a statement it holds is written with nothing looked up but the cache.
- **The notifications** wait in a deque on the connection until they are taken or the connection is reset.

### The logins' cryptography

SHA-256, HMAC-SHA-256, PBKDF2-HMAC-SHA-256 and MD5 are the driver's own, unexported, used for the login alone, and give way to `x/crypto` when it is built. The client's SCRAM nonce is 18 bytes of `crypto/rand`, base64-encoded. The server's signature is checked before the login is taken as done, and a server that ends the exchange without one is refused, so a server that does not know the password cannot pass for one that does.

### Not in this version

- **TLS,** and with it SCRAM-SHA-256-PLUS and hosted databases that require TLS, until `x/tls`.
- **The GSSAPI, SSPI and OAuth logins,** and `requirepeer`, which reads the socket's peer.
- **Replication,** and protocol 3.2.
- **Text forms the server writes only when asked:** dates in a `DateStyle` other than ISO, intervals in the `sql_standard` and `postgres_verbose` styles, and arrays of `box`, whose elements are apart by `;`. Each is refused as a `Mapping` failure, and is read through `VarChar`.
- **`CopyFrom` for a column of a type with no binary form here:** `CopyFromReader` loads it from text.

### Tests

- **Without a server:** each message written and read; `?` found and refused in every lexical place; each type both ways in each format, the unsigned ones included; the text forms, arrays' with their quotes, escapes, `NULL`s and refusals, dates before the first year and zones' offsets, intervals in both styles; SHA-256 against FIPS 180-4's examples, HMAC-SHA-256 against RFC 4231's, PBKDF2-HMAC-SHA-256 against RFC 7914's section 11, MD5 against RFC 1321's test suite, and the SCRAM exchange against RFC 7677's example; `ParseConfig` in both forms, every keyword and its refusals, several hosts, the service file and the password file. A server the tests play on a local socket checks the MD5 login, `require_auth` refusing it, and `connect_timeout` bounding a login that never ends.
- **With a server:** in CI, each major version PostgreSQL supports, installed on the runner by `.github/ci/postgres/setup.sh` with a role for each login, none a superuser, and the job failing on a test that skips; locally, in containers. Without a server the tests skip with a message, the database named by `POSTGRES_TEST_DATABASE`. Each login, each type, domains and arrays of domains and of enums, the cache and its eviction and its modes, pipelines and batches, transactions, a cancelled statement, each error's kind, a Unix socket, `require_auth`, `target_session_attrs`, `hostaddr`, a host that fails passing to the next, notifications kept, waited for, timed out and dropped by the reset, and `COPY` in each direction, refused rows and refused statements included.
- **The conformance suite comes with this driver:** `sqltest.TestDriver(connector, dialect)` runs every behaviour this note gives a driver, in standard SQL alone, and returns what failed; a `Dialect` gives the names a database spells its own way, `BYTEA` for `VARBINARY`. Any driver of `x/sql` is held to the same suite; this driver passes it on each version.

### Measured

Against Go's `database/sql` over pgx's adapter, and pgx's own pool, the fastest of Go's drivers, through each one's pool with its defaults (`sql/postgres/bench/snello` and `sql/postgres/bench/go`, `make bench BENCHED=sql/postgres` with `POSTGRES_TEST_DATABASE` set): a row by its key into a struct, a table's 1,000 rows into structs, and an update of two arguments, on one table, against one server.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1; the benchmarks in the Linux container of Snello's development image (Linux 7.0.14, eight cores), PostgreSQL 17.12 in a container of its own on the same Docker network; Snello at e85b925 with clang 19.1.7, Go 1.27.2 and pgx 5.13.0; the median of three rounds, the two languages taking turns in each.

| Row | `x/sql` with `x/sql/postgres` | `database/sql` with pgx | pgx's pool |
|---|---|---|---|
| A row by its key | 70.6 µs, 2 allocs, 21 B | 83.0 µs, 25 allocs, 1,103 B | 84.8 µs, 18 allocs, 851 B |
| 1,000 rows into structs | 232 µs, 4.3 million rows a second, 2,009 allocs, 168 KB | 436 µs, 2.3 million rows a second, 6,241 allocs, 253 KB | 528 µs, 1.9 million rows a second, 10,985 allocs, 419 KB |
| An update of two arguments | 152 µs, 1 alloc, 8 B | 177 µs, 5 allocs, 247 B | 169 µs, 3 allocs, 153 B |

Every row is ahead, on time, allocations and bytes alike. Most of a row's time is the round trip to the server, the same for each driver; the rest is the driver's. The allocations left are what the program keeps: each row's `string` and `Decimal`.

**What measuring changed.** The first measurement had the update behind pgx's pool on memory, 4 allocations and 613 bytes a statement against 3 and 153: each send made a new queue and a new buffer for its messages. The queue now swaps with the results it becomes, and the buffer is kept on the connection, each change measured alone: the first took the update to 3 allocations and 197 bytes, the second to 1 and 8.

### What follows

A program in `_examples` against PostgreSQL in a container, `docker compose` starting it, as the owner set the order: the driver first, then the example.
