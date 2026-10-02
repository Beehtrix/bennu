# Better streams

Status: an idea, not planned. Decided on 2026-09-29: `stream.Stream` stays the
only stream type for now, and livegen rejects a live component in a stream row.

This note records the design discussed on 2026-09-28 and 2026-09-29, with
every caveat and trap found so far. The statements about Phoenix come from its
1.2.8 source and from runs of the unmodified 1.2.8 client in a headless
browser. None comes from memory. Section 10 lists the sources.

## 1. Where things stand

### What a stream keeps

- `Stream[T]` keeps the operations pending since the last render, and the
  tree render consumes them.
- The client's DOM has the only copy of the rows.
- One exception exists. The interpreter keeps the last rendered tree, and that
  tree holds the rows of the last batch until the next render. After a join
  with 100000 rows a page held about 60 MiB until its first event. A page
  without events keeps that memory for its whole life. Phoenix stores nothing
  for the rows of a stream. Source: `interpreter/interpreter.go`, the two
  assignments to `s.tree`, and `tree/list.go`, where a list appends its rows.

### Why a stream row holds no live component

- A nested component's state is a part of its caller's state. The template
  passes a pointer to it, `@counter(lv, &it.Counter)`.
- An event's name holds the component's id path, for example
  `Items[3]/counter:Inc`. For a component in a row, the generated
  `DispatchTarget` runs the loop again over the state and compares the keys
  through `component.RowKeys` and `component.MatchKey`.
- A stream has no rows in the state at the time of an event, so the replay
  finds nothing.
- livegen rejects the call in `consumeRowCall`, also inside a keyed loop
  nested in the row. The error gives the position, the callee, the reason and
  the way out.

### What a stream row accepts today

| In a stream row | livegen |
|---|---|
| Text and attributes from the item | accepts |
| A handler of the template's state with the row's key | accepts |
| A plain templ component, `@badge(user.Name)` | accepts |
| A form | accepts, and all rows share one form field of the state |
| A keyed loop nested in the row | accepts |
| A Go code block | accepts |
| A live component call | rejects |
| `break` and `continue` in the row's own code blocks | rejects |
| A handler with the row's item as its receiver | rejects, in a keyed loop too |

A handler's receiver has to be the template's state parameter. Source:
`generator/bindings.go`, `receiverType`.

### The pattern in use today

```go
// Toggle flips a user between active and inactive and patches its row.
func (u *users) Toggle(lv live.Ctx, id int) {
	user, ok := u.dir.get(id)
	if !ok {
		return
	}
	user.Active = !user.Active
	u.dir.put(user)
	u.Users.Insert(user, stream.UpdateOnly())
}
```

```
<button class="toggle" phx-click={ u.Toggle(user.ID) }>toggle</button>
```

Phoenix's own stream documentation shows the same pattern. Its examples load
the record again by its id in the handler, `get_song!(id)`.

### The costs of that pattern

1. Every change replaces the row's markup. A change reaches the client
   only as a new insert of the whole row. The client sets the row to the
   server's markup, so text typed into an unfocused input of the row is reset,
   and so is an open `details` element.
2. Every handler checks the key. The key comes from the client, and the
   server holds no list of the rows on the page. The handler has to check the
   record's existence and the user's right to change it.
3. Five key types. livegen binds a handler parameter of the types string,
   int, int64, float64 and bool. A key of a named type, such as
   `type UserID int`, needs a conversion in the template and in the handler.
   Source: `read/read.go`, `generator/bindings.go`.
4. A handler's error is dropped. livegen accepts a handler with an error
   result, and the generated entry calls the handler and returns nil. A failed
   load in a row handler has no path to the page.
5. Reused row markup is unchecked. A plain templ component can hold a
   row's markup with its buttons, with the event name passed as text. livegen
   checks no binding inside it, so a wrong `phx-value` name crashes the page's
   process at the click. The row's element itself stays in the page's
   template, since the keys transform requires the row to be one element with
   `id={ id }`.
6. No checked way to vary a row's buttons. A live template has no `if`
   yet.
7. Two lists with one stream name. Two list components with streams of one
   name and equal keys write one DOM id twice, and a delete hits the wrong
   list. Each use needs a name or keys of its own.
8. Nested rows lose their nodes. The rows of a keyed loop nested in a
   stream row lose their DOM nodes at every insert of the stream row, unless
   each has an `id` attribute.

### State in the browser works today

A Phoenix JS command written as JSON in a constant `phx-click` attribute runs
in a stream row, and the class it sets stays on the row after a later insert.
Small states such as "expanded" need no server state that way. livetempl has
no Go helper for writing the command, and livegen checks nothing in it.

### A keyed loop against a stream, measured with 100000 rows

| Page | Time per event | Diff for one changed row |
|---|---|---|
| Keyed loop | 0.32 to 0.39 s | 52 bytes |
| Stream | 45 to 70 microseconds | 356 bytes |

A keyed loop holds every row in the state, and every event renders and
compares every row. A stream sends the changed row whole, with its statics.

## 2. What Phoenix does

### The server

- A LiveComponent's state is apart from the LiveView's assigns. The channel
  process has a store of components by cid. Each entry holds the module, the
  id, the component's assigns, its private map and the fingerprints of its
  last render. Source: `lib/phoenix_live_view/channel.ex`,
  `lib/phoenix_live_view/diff.ex`.
- Phoenix creates the state at the first connected render of the call site:
  `mount/1`, then `update/2` with the assigns of the call site. A later render
  with the same module and id finds the stored state and calls `update/2`
  alone.
- Phoenix takes a LiveComponent as a stream's row. Two fixtures of its tests
  do so, `StreamResetLCLive` and `StreamNestedComponentResetLive` in
  `test/support/live_views/streams.ex`.
- In both fixtures the component is the row itself. Its root element is the
  direct child of the stream's container and has the DOM id. No Phoenix test
  has a component inside a row's element, and a livetempl row can only have
  that second shape.
- The tests cover a reset. No test covers a delete or a limit for a row with a
  component.
- A component in a row keeps its state through a reset inserting the row
  again.
- With a component in every row the server holds state per row: the
  component's assigns, with the item when the template passes it. The stream's
  own items are freed after the render.
- The server removes a component after the client's report, after a change of
  the root template, or at the end of the process. A stream's delete, limit
  or reset removes nothing on the server.
- An event with a cid goes to the stored state of that cid. The server needs
  no stream item for it, and it answers an unknown cid with an empty reply.
- A component's state never survives a reconnect.
- The documentation does not mention a LiveComponent in a stream row. It warns
  that the assigns of every live component stay in memory.

### The client

- A component travels as its cid, a JSON number among the row's dynamics, and
  as its tree under `"c"` with `"s"` and `"r":1`. The client writes
  `data-phx-component`, `data-phx-view` and `data-phx-id` on the root element
  itself.
- An event reaches a component only through `phx-target`. Its payload then has
  `"cid"`. Without `phx-target` the event goes to the view, also from inside a
  component.
- The client drops a stream's rows from its rendered tree after writing them
  to the page. A change inside a row reaches the client as a new insert of the
  whole row, or as a component's diff under `"c"`.
- When a row with a component leaves the DOM, the client sends
  `cids_will_destroy`, waits for an ok reply, and sends `cids_destroyed`. The
  reply to the second message lists the deleted cids.
- The reports have gaps. A row inserted or updated by a patch and trimmed by
  the limit in that same patch leaves without a message. A join patch sends no
  message for any removed row.
- The reports depend on the DOM attributes alone. Markup with
  `data-phx-component` and `data-phx-view` written by a server made the client
  send both messages for a deleted row, with no `"c"` key in any payload.
- When a delete or a reset removes a row and the same patch inserts it again,
  the row keeps its DOM node.
- A nested tree with `"r":1` and no `id` on its root element gets a new
  `data-phx-id` on every insert of its row. The client then replaces that
  element instead of patching it.
- For a row without `data-phx-component` the client reports no removal, also
  when a limit trims the row.

### The client's answers to a wrong server

| The server's answer to a destroy message | The client |
|---|---|
| An error reply to `cids_will_destroy` | logs an error and sends no second message |
| No reply | disconnects after 30 s and reloads the page 5 to 10 s later |
| An ok reply to `cids_destroyed` without `"cids"` | raises an uncaught TypeError |

### livetempl today

- It sends no `"c"` key and no cid, and it writes no `phx-target`. A nested
  component is a plain nested tree, and the event's name holds the component's
  id path.
- It reads event, value and meta from an event's payload and ignores a cid.
- It answers a `cids_will_destroy` frame with `phx_error` and ends the page's
  session, so the client joins again. The client sends that frame only for
  elements with `data-phx-component`, and livetempl writes none.

## 3. The design: four types

In every type `T` is the item and `S` the state of the row's components.

| Type | The server keeps | A live component in a row | The item at an event | State through an insert or a reset |
|---|---|---|---|---|
| `Stream[T]` | pending operations | rejected | loaded by the page's handler | none |
| `CachedStream[T]` | every row, by key | accepted | from the cache | `Insert` and `Reset` replace it, `Upsert` keeps it |
| Third type, `[T, S]` | item and state apart, by key | accepted | from the cache | kept |
| `CachedLazyStream[T, S]` | the state alone, by key | accepted | loaded by a function | kept |

- The opt-in is the type. livegen sees the type of the state's field through
  its scan and accepts a live component in the rows of the caching types
  alone. The developer chooses the memory cost by choosing the type.
- The order is `CachedStream` first. The third and the fourth type come only
  when `CachedStream` proves troublesome.
- The name of the third type is open: `StatefulStream[T, S]` or
  `PairedStream[T, S]`.
- A fifth form was discussed first, a loader without a state: each event loads
  the row, and the component keeps no state between two events.

## 4. CachedStream, the rules decided

```go
// UserRow is a row: the record and the state of the row's component.
type UserRow struct {
	User User
	Note noteEditor
}

// noteEditor is the component's state. The database has no such field.
type noteEditor struct {
	Open  bool
	Draft string
}

func (n *noteEditor) Toggle(lv live.Ctx) { n.Open = !n.Open }
```

```
for id, row := range u.Users.Items() {
	<tr id={ id }>
		<td>{ row.User.Name }</td>
		<td>@noteEditor(lv, &row.Note)</td>
	</tr>
}
```

| Call | The client | The cached state of the row |
|---|---|---|
| `Insert(row)` | adds the row, or updates a known id in place | starts from zero |
| `Upsert(key, fn)` | the same | kept for a known key |
| `DeleteKey(key)` | removes the row | dropped |
| `Reset(rows)` | removes every row, then adds the new ones | lost |

- `Insert` is for a new record. An insert of a known key replaces the cached
  row.
- `Upsert(key, fn)` gives `fn` the cached row, or a zero row for a new key.
  The function sets the record and leaves the state alone:

```go
func (u *users) Rename(lv live.Ctx, id int, name string) {
	user := u.db.Rename(id, name)
	u.Users.Upsert(id, func(row *UserRow) { row.User = user })
}
```

- `Reset` loses the state of every row. The maintainer accepted this. The
  client can see the difference from Phoenix, so the book needs an aside.
- A reconnect clears the cache, since mount builds the state again. Phoenix
  loses component state on a reconnect too.
- An event finds its row in the cache by the key. The lookup replays no loop,
  so the row's position has no effect.
- Rows are pointers, so render and handler share one object.
- A component's handler has no reference to the stream. Dispatch marks the
  row for sending when it routes an event to a component of the row.
- A limit on a `CachedStream` logs a warning through `log/slog`.
- On the wire every operation stays a Phoenix stream insert, delete or reset.

## 5. Caveats and traps of the cache

### 5.1 Rows trimmed by a limit stay in the cache

The client trims by the limit and reports nothing for a row without
`data-phx-component`. The cache keeps such rows until a reset or a reconnect.
A feed with a limit grows on the server without bound.

| Way out | Gap |
|---|---|
| The stream repeats the client's rules for positions and limits and drops the same rows | The server depends on the client's rules, quirks included. The oracle of the model test has them already |
| The server writes `data-phx-component` and `data-phx-view` on each row, and the client reports removed rows | No report for a row inserted and trimmed by one patch, and none on a join. The server has to answer both destroy messages. Phoenix writes these attributes for its own components only |
| A warning for a limit on a caching stream | The cache grows as before |

### 5.2 An insert of a known key replaces the state

`Insert(UserRow{User: user})` has a zero `Note`. A developer calling `Insert`
in the place of `Upsert` closes an open editor and loses its draft. Phoenix keeps a
component's state apart from the item, and `update/2` merges the new item into
the stored state.

### 5.3 A reset loses the state

A reload closes every editor. Phoenix keeps the state of a row inserted again
by the reset. The stream could keep the state of every key present in the new
rows, at little cost, since it has the cache by key. The third type does so.

### 5.4 A handler's change does not reach the client by itself

A stream sends a row only with a pending insert. In a test the handler ran to
its end, and the client received the empty diff `{}`. The component's handler
cannot call `Upsert`, since its receiver is the component's state. A missing
call gives no error, so a rule for the developer is not enough, and dispatch
has to mark the row.

### 5.5 Each event of a row's component sends the whole row

Without the `"c"` key a component has no diff of its own. The row is sent
again whole, and the client sets the whole row to the server's markup. Phoenix
sends a diff with the single key `"c"` and patches the component's element
alone, so the rest of the row keeps its DOM state.

### 5.6 Render and handler need one object

`Items()` yields copies today, so `&row.Note` in a row is the address of a
copy. In a keyed loop livegen rejects `&it` for elements held by value. The
caching stream has to hold and yield `*T`.

### 5.7 The nested component's root element needs an id

Without an `id` the client replaces that element on every new insert of the
row, and an input inside it loses its focus and its text.

### 5.8 The cache is a second copy of the data

It holds the item as inserted, and the database may have changed since. The
handler works on the cached copy and saves its change itself.

### 5.9 Row ids and keys

- The sugar transform names a stream loop's row id after the ranged
  expression. A call in a stream row came out as
  `lv.WithID(live.RowID("Users.Items()", _key7_6))`.
- In a stream loop the key variable holds the DOM id, `users-3`, and not the
  key, `3`. The cache needs one text form for its keys, and the row id has to
  use the same form.
- `component.KeySegment` escapes `%`, `/`, `:`, `[` and `]` in a row id. A
  lookup by a key from a row id has to undo or repeat that escaping.

### 5.10 Memory

The server holds every row of the page, per page. The stream keeps its
savings of work: it renders and sends the pending rows alone, and no event
compares the other rows.

### 5.11 What the cache does well

- A forged id finds nothing, since the cache holds only this page's rows.
- An event needs no load, so it has no load error.
- The row's position has no effect on the routing.

### 5.12 If the server ever writes component markers

The server then has to answer `cids_will_destroy` and `cids_destroyed` by the
table in section 2. Today it answers with `phx_error`, and the client joins
again.

### 5.13 Tests

The client model and the oracle of the model test have no component state.
Both need it for a caching stream, and the two destroy messages too when the
server writes markers.

## 6. Traps of the loading forms

These hold for a loader without a state and for `CachedLazyStream`.

- Every event on a row costs a load.
- A load may end in an error. Dispatch needs an answer for a missing row and
  for an error, and a handler's error result is dropped today.
- The key comes from the client, so the loader checks it. The loader is the
  one place for that check.
- The key arrives as text. The loader takes text, or livegen converts it, with
  the five types of section 1.
- Without a cached state a component keeps no state between two events. A
  state such as "expanded" then has no place on the server.
- After the component's handler the row is sent again, which needs the item.
  The loaded item serves for that.
- The handler still saves its change itself.

## 7. Smaller steps that need no cache

1. A narrower rejection. livegen also rejects a live call in a stream row
   whose state is the template's state, such as `@rowButtons(lv, t, u.ID)`.
   That state exists at the time of the event. The call needs a
   `DispatchTarget` case returning the state without a replay of the loop. A
   hand-written page in that shape worked in a browser. The step gives a row
   reusable markup with checked handler bindings and typed `phx-value`
   parameters, at no memory per row.
2. A Go helper for JS commands, for states that can stay in the browser.
3. The stored tree drops a stream's rows after sending them. This removes
   the memory of the last batch.
4. A path for a handler's error. Every loading handler needs one.

## 8. Open questions

- The name of the third type.
- Whether `Reset` keeps the state of the keys present in the new rows, like
  Phoenix.
- The answer to a limit on a caching stream: a warning, the client's rules
  repeated on the server, or component markers.
- The place of a warning. For now it goes to the server's log through
  `log/slog`. The plan has an entry for warnings on the page in development.
- Whether a row's component should become a Phoenix component on the wire,
  with a cid and the `"c"` key. That is Phoenix's form. It needs a store of
  component states, component diffs, the two destroy messages and a second
  component model beside the present one.

## 9. A prototype of CachedStream

`better-streams-prototype.patch`, beside this note, holds a prototype of
`CachedStream`. An agent of a design run wrote it on 2026-09-29 in a copy of
the repository. The run failed before its judges and its skeptics could work.
A second run on the same day reviewed it in part, until the end of the usage
credits. Section 9.4 has the results.

- The patch changes the tangled Go files and not the book. The next tangle
  would overwrite it, so it is a reference for the work in the book.
- Its base is the working tree of 2026-09-29, after the stages 4, 6 and 7 of
  the streams plan. It holds the prototype's tests and test cases too.
- It applies to a fresh copy of that tree with `git apply`. After
  `go run ./cmd/livegen e2e/support` the Go tests of `stream`, `transform`,
  `generator` and `e2e/support` pass there.
- Its ten browser specs pass. The partial review ran them.

### 9.1 What the prototype contains

| Part | Content |
|---|---|
| `stream/cached_stream.go` | `NewCached`, `Insert`, `Upsert`, `Delete`, `DeleteKey`, `Reset`, `Items`, `Consume`, `Resend` |
| `stream/stream.go` | `Option` renamed to `OptionFn`, after the Go rule for function types |
| `transform/keys.go` | `streamType` in the place of `streamsOver`, and a second marker, `/* cached stream */` |
| `generator` | the rejection spares a cached stream, and a row case without a replay of the loop |
| `e2e/support/scores.*` | a fixture page with a counter in every row, a unit test and a model test |
| `e2e/tests/scores.spec.js` | ten browser specs |

The generated `DispatchTarget` finds the row by its key and marks it for
sending in one call:

```go
func (s *scores) DispatchTarget(id string) (any, bool) {
	if keys := component.RowKeys(id, "Users.Items()"); len(keys) == 1 {
		if id, row, ok := s.Users.Resend(keys[0]); ok {
			_ = id
			_ = row
			return &row.Counter, true
		}
		return nil, true
	}
	return nil, false
}
```

### 9.2 Choices of the prototype worth a second look

- A delete drops the row at the render, not at the call. An event handled
  before the render still finds the row.
- A delete keeps a row inserted in the same render. The client keeps that
  row too, since it applies the deletes before the inserts.
- A reset drops the rows absent from its items. A row inserted before the
  reset in the same render stays.
- The cache's key is the escaped DOM id, `component.KeySegment(domID)`, so
  the stream package imports the component package.
- `Resend` marks the row before the handler runs. The entry holds the
  row's pointer, so the render after the handler shows the handler's change.
- The row id keeps the name `Users.Items()`, as the sugar transform writes
  it today.
- A limit logs a warning and the cache keeps every row. One spec shows a
  trimmed row with its count kept.

### 9.3 A second prototype

A second agent wrote another `CachedStream` with other choices. It keeps the
rows by the DOM id without escaping, marks a row through `Mark(id)`, takes a
nil key function as "the item is its own key", and takes a nil function in
`Upsert`. Its code exists only in the temporary directory of the session.

### 9.4 The partial review

Three of seven agents did real work before the end of the credits. Their
reports, a test of 21 template shapes and its output, and two browser runs are
in `better-streams-research/partial-review/`. The attacks, the design document
and its critic never ran.

- The rules review confirmed the order rules of the streams stage 8 against
  Phoenix's source. The client lets the earliest call decide the placement of
  a row with two inserts in one patch.
- The client review ran the whole browser suite in its copy, with 82 passed.
  The three failures were the thermostat specs, since the example server was
  not running in the copy.
- The code review ran 21 template shapes through the prototype's livegen.

| Shape | Result |
|---|---|
| Two components in one row | works |
| A component in a keyed loop inside a cached row | works |
| A cached stream in a nested component | works |
| A plain stream beside a cached one | works |
| A cached stream through a nested struct field | works |
| A cached stream reached through a loop variable | misleading rejection |
| A cached stream under an import alias | misleading rejection |
| A cached stream nested in a cached row | misleading rejection |
| A stream loop's id variable named `keys` | broken generated code |
| Two templates on one state type, with other loop variable names | rejected, as for a keyed loop |

The misleading rejections ask for a field of the type `*stream.CachedStream`,
and each case has one. The check resolves only paths from the state
parameter, and it compares the type's text with `*stream.`.

The broken case has a cause in the present code too: the generated
`DispatchTarget` uses the identifiers `keys` and `component`, and a loop
variable of either name shadows them. The plan records it as a bug.

## 10. Sources

- Phoenix LiveView 1.2.8, fetched from
  `https://raw.githubusercontent.com/phoenixframework/phoenix_live_view/v1.2.8/`:
  `lib/phoenix_live_view.ex`, `lib/phoenix_live_view/live_stream.ex`,
  `lib/phoenix_live_view/diff.ex`, `lib/phoenix_live_view/channel.ex`,
  `lib/phoenix_live_component.ex`,
  `test/phoenix_live_view/integrations/stream_test.exs`,
  `test/support/live_views/streams.ex`.
- The client in use:
  `e2e/node_modules/phoenix_live_view/priv/static/phoenix_live_view.esm.js`.
- livetempl: `stream/stream.go`, `generator/components.go`,
  `generator/bindings.go`, `transform/keys.go`, `transform/sugar.go`,
  `component/row.go`, `live/event.go`, `interpreter/interpreter.go`,
  `e2e/support/users.go`, `book/TEMPL.org`.
- Two research runs of 2026-09-28 and 2026-09-29 with several agents. The
  first read both code bases and ran the unmodified client in a headless
  browser against a scripted server. Skeptics then checked 126 findings and
  corrected 18. The measurements in this note come from that run. Its raw
  findings and nine of its experiments are in `better-streams-research/`.
