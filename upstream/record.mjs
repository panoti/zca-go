// Runs the real zca-js without a network and writes down what it sends and what it makes of the answers.
// The Go tests must do the same. Everything here is made up: keys, ids (they start with 999), texts.
//
//   node upstream/record.mjs <built zca-js checkout> [output folder, default upstream/golden]
//
// The checkout is the commit in files.json, built with: npm ci --ignore-scripts && npx tsc
import crypto from "node:crypto";
import fs from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import zlib from "node:zlib";

const here = path.dirname(fileURLToPath(import.meta.url));
if (!process.argv[2]) throw new Error("usage: node record.mjs <built zca-js checkout> [output folder]");
const root = path.resolve(process.argv[2]);
const out = path.resolve(process.argv[3] ?? path.join(here, "golden"));
const load = (file) => import(pathToFileURL(path.join(root, "dist", file)).href);
const need = createRequire(path.join(root, "package.json"));

// Some calls use the local time.
process.env.TZ = "UTC";
const NOW = 1750000000000;
const RealDate = Date;
globalThis.fetch = () => { throw new Error("no network while recording"); };
globalThis.Date = class extends Date {
    constructor(...args) {
        super(...(args.length ? args : [NOW]));
    }
};
Date.now = () => NOW;
Math.random = () => 0.42;

const { API } = await load("apis.js");
const { createContext } = await load("context.js");
const utils = await load("utils.js");
const { login, getServerInfo } = await load("apis/login.js");
const { loginQR } = await load("apis/loginQR.js");
const { Listener } = await load("apis/listen.js");
const { CookieJar } = need("tough-cookie");
const { WebSocketServer } = need("ws");

const SECRET = Buffer.from("0123456789abcdef").toString("base64");
const UID = "999000000000000001";
const readCase = (name) => JSON.parse(fs.readFileSync(path.join(here, "cases", name), "utf8"));
const write = (name, value) => {
    const file = path.join(out, name);
    fs.mkdirSync(path.dirname(file), { recursive: true });
    fs.writeFileSync(file, JSON.stringify(value, null, 2) + "\n");
};
const services = new Proxy({}, { get: (_, key) => (typeof key == "string" ? [`https://${key.replaceAll("_", "-")}.zalo.test`] : undefined) });

/** A logged-in context whose requests end up in `requests`; `answer` says what comes back. */
function newContext(requests, answer) {
    const ctx = createContext();
    Object.assign(ctx, {
        uid: UID,
        imei: "made-up-imei",
        cookie: new CookieJar(),
        userAgent: "made-up-agent",
        language: "vi",
        secretKey: SECRET,
        extraVer: { phonebook: 7 },
        loginInfo: {},
        settings: {
            features: {
                socket: { retries: {}, close_and_retry_codes: [], rotate_error_codes: [], ping_interval: 1e6 },
                sharefile: { max_file: 50, max_size_share_file_v3: 1000, chunk_size_file: 4, restricted_ext_file: ["exe"] },
            },
        },
    });
    ctx.options.logging = false;
    ctx.options.polyfill = async (url, options = {}) => {
        const u = new URL(url);
        const query = Object.fromEntries(u.searchParams);
        const request = { method: options.method ?? "GET", url: u.origin + u.pathname, query };
        if (options.body instanceof URLSearchParams) request.form = Object.fromEntries(options.body);
        else if (options.body) request.file = readFile(options);
        request.headers = Object.fromEntries(new Headers(options.headers).entries());
        requests.push(request);
        return answer(request);
    };
    return ctx;
}

/** The one file in a multipart body. */
function readFile({ headers, body }) {
    const boundary = "--" + /boundary=(.*)$/.exec(headers["content-type"])[1];
    const text = body.toString("latin1");
    const start = text.indexOf("\r\n\r\n") + 4;
    const head = Buffer.from(text.slice(0, start), "latin1").toString();
    const content = body.subarray(start, text.lastIndexOf("\r\n" + boundary));
    return {
        field: / name="([^"]*)"/.exec(head)[1],
        name: /filename="([^"]*)"/.exec(head)[1],
        type: /Content-Type: (.*)\r/i.exec(head)[1],
        md5: crypto.createHash("md5").update(content).digest("hex"),
    };
}

/** Cases are JSON. "$undefined" is a missing argument, {"$file": name, "size": n} a file that has n times the letter a. */
function toArguments(value) {
    if (value === "$undefined") return undefined;
    if (Array.isArray(value)) return value.map(toArguments);
    if (value === null || typeof value != "object") return value;
    if ("$file" in value) {
        const { $file: filename, size, width, height } = value;
        return { data: Buffer.alloc(size, "a"), filename, metadata: { totalSize: size, width, height } };
    }
    return Object.fromEntries(Object.entries(value).map(([k, v]) => [k, toArguments(v)]));
}

const json = (value, init) => new Response(JSON.stringify(value), { headers: { "content-type": "application/json" }, ...init });
/** The compressed answers and the connection are Go's own business, so these headers are not compared. */
function comparable(request, { params, headers }) {
    const { headers: sent, ...rest } = structuredClone(request);
    if (params) {
        const holder = rest.form?.params ? rest.form : rest.query;
        rest.params = holder.params ? JSON.parse(utils.decodeAES(SECRET, holder.params)) : null;
        delete holder.params;
    }
    if (headers) {
        delete sent["accept-encoding"];
        rest.headers = sent;
    }
    return rest;
}

// ---- 1. every call that is ported -------------------------------------------------------------------------------
async function recordCalls() {
    const names = fs.readdirSync(path.join(here, "cases", "calls")).filter((f) => f.endsWith(".json")).sort();
    for (const file of names) {
        const name = file.slice(0, -5);
        const recorded = [];
        for (const { title, args, answer, plain } of readCase(`calls/${file}`)) {
            const requests = [];
            const data = { error_code: 0, data: answer ?? {} };
            const ctx = newContext(requests, (r) => {
                if (r.method == "HEAD") return new Response(null, { headers: { "content-length": "4321" } });
                return json(plain ? data : { error_code: 0, data: utils.encodeAES(SECRET, JSON.stringify(data)) });
            });
            ctx.loginInfo = { send2me_id: "9995" };
            // Zalo says over the live connection that a file has arrived.
            const files = setInterval(() => {
                for (const [fileId, done] of ctx.uploadCallbacks) {
                    ctx.uploadCallbacks.delete(fileId);
                    done({ fileId, fileUrl: `https://files.zalo.test/${fileId}` });
                }
            }, 1);
            const api = new API(ctx, services, ["wss://ws.zalo.test/"]);
            if (typeof api[name] != "function") throw new Error(`zca-js has no call ${name}`);
            let error;
            await api[name](...args.map(toArguments)).catch((e) => (error = e));
            clearInterval(files);
            // A call that is refused before anything is sent is a result too; anything else is a broken case.
            if (error && requests.length > 0) throw error;
            recorded.push({ title, args, answer, plain, refused: !!error, requests: requests.map((r) => comparable(r, { params: true })) });
        }
        write(`calls/${file}`, recorded);
    }
    return names.length;
}

// ---- 2. signature, encryption, event data -------------------------------------------------------------------------
function sealEvent(text, encrypt, key) {
    if (encrypt == 0) return text;
    const body = encrypt == 3 ? Buffer.from(text) : zlib.deflateSync(Buffer.from(text));
    if (encrypt == 1) return body.toString("base64");
    const iv = Buffer.alloc(16, 1), aad = Buffer.alloc(16, 2);
    const cipher = crypto.createCipheriv("aes-128-gcm", Buffer.from(key, "base64"), iv);
    cipher.setAAD(aad);
    return encodeURIComponent(Buffer.concat([iv, aad, cipher.update(body), cipher.final(), cipher.getAuthTag()]).toString("base64"));
}

async function recordWire() {
    const cases = readCase("wire.json");
    const signatures = cases.signatures.map(({ type, params }) => ({ type, params, signature: utils.getSignKey(type, params) }));
    const loginKeys = cases.loginKeys.map(({ type, imei, firstLaunchTime }) => {
        const e = new utils.ParamsEncryptor({ type, imei, firstLaunchTime });
        const key = e.getEncryptKey();
        return { type, imei, firstLaunchTime, ...e.getParams(), key, sealed: utils.ParamsEncryptor.encodeAES(key, cases.text, "base64", false) };
    });
    const events = [];
    for (const encrypt of [0, 1, 2, 3]) {
        const data = sealEvent(cases.event, encrypt, SECRET);
        const opened = await utils.decodeEventData({ data, encrypt }, SECRET);
        events.push({ encrypt, data, opened: JSON.parse(JSON.stringify(opened)) });
    }
    write("wire.json", {
        secret: SECRET,
        text: cases.text,
        signatures,
        loginKeys,
        sealed: utils.encodeAES(SECRET, cases.text),
        events,
        messageTypes: Object.fromEntries(cases.messageTypes.map((t) => [t, utils.getClientMessageType(t)])),
    });
}

// ---- 3. login -----------------------------------------------------------------------------------------------------
async function recordLogin() {
    const requests = [];
    const ctx = newContext(requests, (r) => json({ error_code: 0, data: r.url.endsWith("getLoginInfo") ? "" : { setttings: {} } }));
    await getServerInfo(ctx, { viewerKey: "made-up-viewer" });
    await login(ctx, true).catch(() => {});
    await getServerInfo(ctx, { spMtn: 3, bkt: 4, floatMenuPos: "null" });
    const session = requests.map((r) => comparable(r, { headers: true }));

    const flows = {};
    for (const [name, script] of Object.entries(readCase("login_qr.json"))) {
        const sent = [], events = [];
        const answers = structuredClone(script);
        const qr = newContext(sent, (r) => {
            const next = answers[new URL(r.url).pathname]?.shift();
            if (next === undefined) throw new Error(`${name}: no answer left for ${r.url}`);
            return typeof next == "string" ? new Response(next) : json(next);
        });
        const onEvent = (e) => {
            events.push({ type: e.type, data: e.data });
            // Expired (1) and declined (3): zca-js waits forever unless the caller gives up.
            if (e.type == 1 || e.type == 3) setTimeout(e.actions.abort);
        };
        await loginQR(qr, { userAgent: "made-up-agent" }, onEvent).catch((e) => events.push({ error: e.name }));
        flows[name] = { answers: script, events, requests: sent.map((r) => comparable(r, { headers: true })) };
    }
    write("login.json", { session, qr: flows });
}

// ---- 4. the live connection ---------------------------------------------------------------------------------------
async function recordListen() {
    const { settings, frames } = readCase("listen.json");
    const server = new WebSocketServer({ host: "127.0.0.1", port: 0 });
    await new Promise((resolve) => server.once("listening", resolve));
    const ctx = newContext([], () => json({}));
    Object.assign(ctx.settings.features.socket, settings);
    ctx.options.selfListen = true;
    const listener = new Listener(ctx, [`ws://127.0.0.1:${server.address().port}/`]);

    const received = [];
    const frame = (cmd, subCmd, value) => Buffer.concat([Buffer.from([1, cmd & 255, cmd >> 8, subCmd]), Buffer.from(JSON.stringify(value))]);
    const connection = new Promise((resolve) => server.once("connection", resolve));
    const emit = listener.emit.bind(listener);
    let events = [];
    let wake = () => {};
    listener.emit = (event, ...args) => {
        if (event != "connected") events.push({ event, args: JSON.parse(JSON.stringify(args)) });
        wake();
        return event == "error" ? true : emit(event, ...args);
    };
    listener.start();
    const socket = await connection;
    socket.on("message", (data) => received.push(data));

    const recorded = [];
    const step = async (cmd, subCmd, value) => {
        events = [];
        const done = new Promise((resolve) => (wake = resolve));
        socket.send(frame(cmd, subCmd, value));
        await Promise.race([done, new Promise((r) => setTimeout(r, 1000))]);
        await new Promise((r) => setTimeout(r, 5));
        return events;
    };
    await step(1, 1, { key: SECRET });
    for (const { title, cmd, subCmd, encrypt, data } of frames) {
        const got = await step(cmd, subCmd, { encrypt, data: sealEvent(JSON.stringify(data), encrypt, SECRET) });
        recorded.push({ title, cmd, subCmd, encrypt, data, events: got });
    }
    received.length = 0;
    for (const type of [0, 1]) {
        listener.requestOldMessages(type, "9990001");
        listener.requestOldMessages(type);
        listener.requestOldReactions(type, "9990002");
    }
    while (received.length < 6) await new Promise((r) => setTimeout(r, 5));
    write("listen.json", { uid: UID, key: SECRET, frames: recorded, sent: received.map((b) => ({ header: [...b.subarray(0, 4)], data: JSON.parse(b.subarray(4)) })) });
    listener.stop();
    for (const client of server.clients) client.terminate();
    server.close();
}

const calls = await recordCalls();
await recordWire();
await recordLogin();
await recordListen();
console.log(`recorded ${calls} calls, wire, login and listen at ${new RealDate(NOW).toISOString()} (pretend time)`);
process.exit(0);
