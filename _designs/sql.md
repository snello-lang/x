# `x/sql`: SQL databases

Status: built, `x/sql` and `x/sql/sqltest`, and measured; the first driver comes after. This note is the packages' design; where building them changed a decision, the section says so and why.

## What it is for

A program that keeps its data in an SQL database: one interface for statements, transactions, batches and a pool of connections, and drivers that speak each database's protocol behind it. `x/sql` is the interface and `x/sql/sqltest` its driver in memory, for the interface's tests and a program's own. Both are written as packages of a program's own: no function without a body, none of the standard library's privileges, no C.

The interface holds to the SQL standard and to the RFCs alone: what one database does its own way is its driver's, and a driver adds it on its own connection type, which the interface reaches without leaving its pool (below). The first driver, for PostgreSQL, is designed and built in a change of its own, after this one.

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
- **`Query(text)`** ends in **`One<T>()`**, the first row, the rest read and dropped, as Go's `QueryRow` and sqlx's `fetch_one` take it, and `Error` of kind `NoRows` when there is none (SQLSTATE 02000, "no data"); **`Optional<T>()`**, `None` when there is none; **`All<T>()`**, a slice; **`Each<T>(f)`**, which streams: `f` is given each row as a `T`, one at a time, in constant memory, and an `Err` it returns stops the read and is returned, a failure of the program's and not of the connection, which goes back to the pool as it was; **`EachRow(f)`**, the same with each row lent as a `Row`, its text and bytes lent from the driver's buffer with nothing copied.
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
| `NUMERIC`, `DECIMAL` | `sql.Decimal` | its exact text; Snello has no decimal type, and a float would lose digits |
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
- **`Commit()` and `Rollback()` take the transaction.** One dropped without either is rolled back: the drop queues a `ROLLBACK` on its connection, which runs before the connection's next statement, as sqlx's transaction queues its rollback when dropped. A drop does no I/O, so it costs nothing in a task whose scope is cancelled.
- **A `COMMIT` or `ROLLBACK` that fails closes the connection,** since whether the transaction ended is not known, as pgx closes it; no connection goes back to the pool with a transaction open.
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
- **A connection idle for more than 500 ms is checked before it is used,** HikariCP's `aliveBypassWindowMs`, by the driver's `Alive`, which answers without waiting, as go-sql-driver/mysql checks a connection by a read that does not wait. No round trip.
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
	func (c mut Self) Reset()                                  // the session's state undone before the next one
	func (c mut Self) Alive() bool                             // answers without waiting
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
- **`ReadValue`** reads a column in the form of `Value` its type has, and a type the standard does not define as its `VarChar` text: what `Decode` is given.
- **`Defer`, `Reset` and a drop do no I/O,** so a value dropped in a cancelled task queues what it owes and the next statement settles it.
- **A driver adds methods of its own** on its connection type, reached through `Raw()`.

## `x/sql/sqltest`

**A driver in memory,** scripted with the result each statement gives and recording the arguments each was given, so that `x/sql`'s own tests, and a program's tests of its functions written over `sql.DB<C>`, run without a database. Go programs reach for go-sqlmock, from outside the standard library, for this.

- **`sqltest.New()`** gives a `Script`, a handle the test and its connections share; **`script.On(text, response)`** sets the response for a statement's text: **`Rows(columns, rows)`**, each row a `Cell` for each column, `Of(value)` of an `sql.Value` or `ArrayOf(cells)`; **`Affected(count)`**; **`Fail(error)`**; or **`Wait()`**, a statement that runs until its task is cancelled. **`script.Connector()`** is the connector `sql.Open` takes. A statement nothing is scripted for fails with `Syntax`, as a database refuses a statement it cannot read.
- **What ran is recorded:** **`Ran()`**, each statement's text and its arguments as cells; **`Deferred()`**, the statements queued before the next one, as they ran; **`Resets()`**, **`Cancels()`**, **`Opened()`** and **`Closed()`**, for a test to read back.
- **What a test needs to make happen:** **`Kill()`** makes the connections open no longer alive, as a database that restarted leaves them; **`Refuse(failure)`** makes the connector fail, and `Refuse(None)` open again.

**A conformance suite,** `TestDriver(connector)`, which runs every behaviour this note gives a driver against a driver and its database, comes with the first driver, which is what it can be checked against: in memory it would check only its own script.

## The first driver, later

`x/sql/postgres`, PostgreSQL's protocol spoken in Snello as pgx, `lib/pq`, `tokio-postgres`, pgjdbc, Npgsql and asyncpg speak it, is designed and built in a change of its own, after this one, and adds there what PostgreSQL does its own way: its connection strings, its login by SCRAM-SHA-256, its binary formats, a cache of prepared statements, its pipeline, its `CancelRequest`, its own types (`interval` with months and days together, `uuid`, `jsonb`, `inet`) through `Encode` and `Decode`, its codes that the standard leaves to it (40P01, a deadlock, and 57014, a cancelled statement), its error fields beyond the standard's, and the translation of `?` into `$1`, as pgjdbc translates it.

## Not in this version

- **Several statements in one text,** a migration's script: the standard's statement is one, and a database that takes several does so its own way, which its driver may offer through `Raw()`.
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

What the interface costs between a program and a driver, against Go's `database/sql`, through a driver that holds its rows in memory and does nothing else, written for each (`sql/bench/snello` and `sql/bench/go`, `make bench BENCHED=sql`). Go's driver implements `QueryerContext` and `ExecerContext`, so `database/sql` prepares no statement. Against pgx with pgxpool when the first driver is built.

On an Apple M1, eight cores and 16 GB, macOS 27.2.1, in the Linux container of Snello's development image (Linux 7.0.14, eight cores); Snello at e85b925 with clang 19.1.7, and Go 1.27.2; three runs each, every one within 5% of the others.

| Row | `x/sql` | Go's `database/sql` |
|---|---|---|
| `One`, a row by its key into a struct of four fields | 166 ns, 2 allocs, 21 B | 488 ns, 9 allocs, 440 B |
| `Exec`, a statement of two arguments | 132 ns, 0 allocs | 192 ns, 2 allocs, 112 B |
| `All`, 1,000 rows into structs | 56.3 µs, 2,009 allocs, 168 KB | 146.4 µs, 2,228 allocs, 197 KB |
| `EachRow`, 1,000 rows lent, a number and a text's length of each | 2.8 µs, 0 allocs | 109.1 µs, 1,224 allocs, 10 KB |

Every row is ahead. The two allocations of `One` are the row's string and its `Decimal`, which the struct keeps.

**What building it changed.** The first pool cost a statement 866 ns of `Exec`; each change was measured alone and kept for what it gave: reading the clock once per statement where it read five times; an `Error` of two words where its fields made every `Result` 150 bytes; each connection in one boxed entry where every move copied it; no semaphore beside the lock; and a statement that borrows the pool where it counted a reference. `All` was 49.6 µs before the connection moved into its entry, since the benchmarks' driver, which does nothing, then lost its counters to memory; a driver that reads a socket's buffer reads memory either way.
