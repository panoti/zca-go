# Porting from zca-js

The rule: **a zca-js file has one place here, found from its name.** `src/apis/addReaction.ts` → `api/add_reaction.go`,
`api.addReaction()` → `client.AddReaction()`. [`upstream/files.json`](../upstream/files.json) has the exceptions.

| Here | zca-js |
|---|---|
| `zca.go` | `src/zalo.ts` |
| `api/` | `src/apis/`, one file per call, small ones of one topic together |
| `model/` | `src/models/` |
| `errs/` | `src/Errors/` |
| `internal/session/` | `src/context.ts`, `src/apiVersion.ts`, requests of `src/utils.ts` |
| `internal/wire/` | signature, encryption, events and frames of `src/utils.ts` and `listen.ts` |
| `internal/msgsync/` | `src/sync/`: what the phone sends for `SyncMessages` |
| `internal/jar/`, `internal/golden/`, `internal/fakezalo/` | only here: cookies that can be saved, comparing with recordings, a pretend Zalo |

## Port a call

Get zca-js at the commit in `files.json`, next to this repo, and build it:

```sh
git clone https://github.com/RFS-ADRENO/zca-js ../zca-js
git -C ../zca-js checkout "$(jq -r .commit upstream/files.json)"
(cd ../zca-js && npm ci --ignore-scripts && npx tsc)
```

`getAllFriends` is a finished example: [case](../upstream/cases/calls/getAllFriends.json),
[code](../api/get_all_friends.go), [test](../api/get_all_friends_test.go).

1. **Cases.** Write `upstream/cases/calls/<name>.json`: a list of `{"title", "args"}`, the arguments as zca-js takes them. One
   case for each branch in the zca-js code, also for input it refuses. Everything made up; IDs start with `999`.
   `"$undefined"` is a missing argument, `{"$file": "a.jpg", "size": 3, "width": 30, "height": 20}` a file. `"answer"` is the
   data that every request of the case gets back; without it that is `{}` for zca-js and `null` for us.
2. **Record.** `node upstream/record.mjs ../zca-js` runs the real zca-js without a network and writes what it would send to
   `upstream/golden/`. Read it. Never edit it by hand.
3. **Code.** Write `api/<name>.go` with `invoke`. Read the zca-js file to the end: what it does with the answer is not in the
   recording, so types and conversions are ported by hand.
4. **Test.** Write `api/<name>_test.go` with `compareCall`. It fails if one field of a request differs. A recording without a
   test fails too. If the call changes the answer, test that with an answer made up from the zca-js types.
5. **List.** Set `state` to `ported`, and `go` to our file, in `files.json`. Then
   `go run ./upstream/check -src ../zca-js -accept src/apis/<name>.ts` notes the version.
6. `gofmt -w . && go vet ./... && go test ./...`

A call that waits for a file to arrive (uploads) gets the word at once if the `answer` of the case has a `fileId`.

## Keep up with zca-js

Every Monday `upstream.yml` compares the newest zca-js with `files.json`, records again, and opens or updates the issue
"zca-js has changed". For each line of it:

| Line | Do |
|---|---|
| Changed | Read the change. Port it, or decide it doesn't matter to us |
| Recording differs | A request changed. Record again, and the Go test shows the field |
| New | `-accept` adds it as `todo` |
| Gone | Decide whether the call should go here too, then `-accept` |

Then `go run ./upstream/check -src ../zca-js -accept <files>`, with `../zca-js` on the new commit. Once nothing differs, the
commit in `files.json` moves by itself. Commit the code, the recordings and `files.json` together.

A change of the login or the live connection is always read by a person: a recording shows requests, not why.

**What this can't see:** what Zalo really answers, and changes at Zalo that zca-js hasn't noticed. GitHub also stops weekly runs in
a public repo after 60 days without activity; it sends a mail, and the Actions page has a button to start them again.

## TypeScript to Go

| Topic | Rule |
|---|---|
| IDs | `model.ID`, always. They are larger than a JavaScript number can hold, and come as text or as a number |
| Numbers, times, text with JSON in it | `model.Int`, `model.Timestamp`, `model.JSONText`: they read every form Zalo uses. An odd value becomes zero, it doesn't lose the event |
| Positions in a text | UTF-16 units: `model.CountUTF16`. An emoji is 2 |
| Optional arguments | An `<Name>Options` struct. The zero value is the default of zca-js |
| Encoding JSON | `wire.EncodeJSON`, not `json.Marshal`, which changes `<`, `>` and `&` |
| `clientId` | `s.NewClientID()` |
| `Accept-Encoding` | Never set it, or Go stops unpacking |
| Errors | Refused by Zalo: `*errs.APIError`. Errors a caller must tell apart are in `errs`, and `zca.go` passes them through |
| Logs | Address and status. Never cookies, keys, QR codes, IMEI, names or texts, also not inside an error |

## Different from zca-js on purpose

| Topic | zca-js | zca-go |
|---|---|---|
| IDs in unencrypted events | Large ones are rounded | Exact |
| QR code expired or declined | Waits forever unless aborted | `ErrQRExpired`, `ErrQRDeclined` |
| Refused login | Some answers with an error are used as if they were good | Status and both error codes are checked: `ErrSessionRefused` |
| Cookies of the live connection | Read once | Read at every connect |
| Count of reconnects | Never starts again | Starts again after 5 stable minutes |
| `clientId` | The time, so two sends in one millisecond are equal | Never repeats |
| Own messages | Only with `selfListen` | Always, marked `IsSelf` |
| One broken event in a frame | The rest is lost | Only that one is lost |
| `Accept` and `Accept-Language` at the QR login | Two values, because the name is written in two ways | One, as a browser sends |
| `getContext`, `getCookie` | Give out the inside | `Credentials` has what a new login needs |
| Encryption of the phone's data | Runs Zalo's own WebAssembly module, downloaded each time | In Go, compared with recordings made by that module: `node upstream/record_sync.mjs`. The phone's signature is not checked, see `OpenMetadata` |
| `syncMessages` | Raw messages with numbers as types | In the form of received messages |
| Client id of an upload and its message | Can repeat within a millisecond | Never repeats, so the comparison ignores which number it is |
| Size of a picture | From a function the user passes | Read from the file |
| Waiting for an uploaded file | Forever | 2 minutes, and `ErrNotListening` at once without `Listen` |
| Parts of a file, files of a message | All at the same time | One after another |
| Asking another server for the size of a video or voice message | With the headers for Zalo | Without them |
| Pictures of a product given as files | Never uploaded, because of a wrong condition | Uploaded |
| Messages in receipts, reactions, recalls | Their fields one by one | `model.MessageRef`, from `Message.Ref()` |
| `custom` | Adds a method | `Custom` makes the call |
| Looking for updates | At every login | Never |

## Not in zca-js

These are from Zalo Web itself, so there is no recording to compare with. Their tests use made-up answers.

| Here | Zalo Web |
|---|---|
| `GetInstalledStickers` | `GET /api/message/sticker/personalized/list` |
| `GetStickerStore` | The file at `dataUrl` of `getStickerCategories` |
| `UploadVoice` | `POST /api/message/voice/upload`, `/api/group/voice/upload`, and the event with `act_type` `voice_aac_success` |
| `model.StickersChanged` | Event with `act_type` `sticker` and `act` `sync` |
| `GetLastSeen` | `GET /api/preloadconvers/get-last-seen`. The answer holds a whole second answer, with its own `error_code`, as text in `data` |
| `model.ReadElsewhere` | `clearUnreads` in the frames with messages and receipts. In the others they are about reactions |
| `model.MuteChanged` | Event with `act_type` `mute` and `act` `set` or `unset` |
| `model.UnreadMarkChanged` | Event with `act_type` `mark_unread` and `act` `add` or `remove`. What it says is in `content`, not in `data` |
| `model.PinnedChatsChanged` | Event with `act_type` `pinned_convers` and `act` `update` |
| `GetPinnedMessages` | `GET /api/board/pin/list`, and for one person `GET /api/friendboard/list` as in `GetFriendBoardList`. Error 265 means that nothing was ever pinned |
| `PinMessage` | `POST /api/board/topic/createv2` with type 2, `GET /api/friendboard/create` |
| `UnpinMessage` | `GET /api/board/unpinv2`, `GET /api/friendboard/multi_unpin` |
| `FriendPinReorder`, `FriendPinForceSync` | `pin_reorder` and `pin_force_sync` of the events with `act_type` `fr` |
| `OldReactions.More`, `.LastActionID` | `more` and `lastActionId` of commands 610 and 611. zca-js calls the parameter of the request `lastMsgId`, but it is `lastActionId` |
| `SyncMessagesOptions.Choose` | Zalo Web takes all chats |
| Code 1 of a picture's upload | Counts as uploaded if there is a `photoId` |
| `SyncSession`, `ErrDisconnected` | Zalo Web ends a sync when its connection drops ("Request lost on socket close"). With a session, `SyncMessages` can go on after it |

## Go rules

[Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments), with two
exceptions, both to stay easy to compare with zca-js: the general package names `api`, `model` and `errs`, and `Get` in names
(`GetUserInfo`).

Also: no goroutine outlives `Listen`; no new dependency without a good reason; the library stores nothing itself.

## Never commit

Cookies, sessions, QR codes, real IDs, names, phone numbers, messages, or anything recorded from the real Zalo.

## Tests with the real Zalo

Only by hand, with your own account: see [`e2e/doc.go`](../e2e/doc.go). They read lists and send a text to your own cloud chat
and to one test group. They risk the account, so run them rarely.
