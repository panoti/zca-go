// Makes test data for internal/msgsync with the encryption module of Zalo Web itself, so that the Go code is compared with
// the original. The keys and texts are made up. The module is downloaded for this and not kept.
//
//   node upstream/record_sync.mjs [module.wasm]
import crypto from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import zlib from "node:zlib";

const out = path.join(path.dirname(fileURLToPath(import.meta.url)), "../internal/msgsync/testdata/recorded.json");

async function download() {
    const site = "https://chat.zalo.me/";
    const get = async (name) => {
        const answer = await fetch(new URL(name, site), { headers: { "user-agent": "Mozilla/5.0 (X11; Linux x86_64) Chrome/142.0.0.0" } });
        if (!answer.ok) throw new Error(`${name}: ${answer.status}`);
        return Buffer.from(await answer.arrayBuffer());
    };
    const worker = String(await get("")).match(/sync-v2-worker\.[0-9a-f]+\.js/)[0];
    return get(String(await get(worker)).match(/libs\/libzproto_wasm_bg\.[0-9a-f]+\.wasm/)[0]);
}

// What wasm-bindgen's module needs from JavaScript: a table of objects, and functions on them.
const table = [undefined];
const add = (value) => table.push(value) - 1;
const get = (i) => table[i];
let wasm;
const memory = () => new Uint8Array(wasm.memory.buffer);
const text = (at, length) => Buffer.from(memory().subarray(at >>> 0, (at >>> 0) + length)).toString();
const imports = {
    __wbindgen_object_drop_ref() {},
    __wbindgen_string_new: (at, length) => add(text(at, length)),
    __wbindgen_number_new: add,
    __wbindgen_error_new: (at, length) => add(new Error(text(at, length))),
    __wbindgen_memory: () => add(wasm.memory),
    __wbindgen_object_clone_ref: (i) => add(get(i)),
    __wbindgen_is_object: (i) => typeof get(i) == "object" && get(i) !== null,
    __wbindgen_is_string: (i) => typeof get(i) == "string",
    __wbindgen_is_function: (i) => typeof get(i) == "function",
    __wbindgen_is_undefined: (i) => get(i) === undefined,
    __wbindgen_throw(at, length) { throw new Error(text(at, length)); },
    __wbg_push: (list, i) => get(list).push(get(i)),
    __wbg_buffer: (i) => add(get(i).buffer),
    __wbg_newwithbyteoffsetandlength: (i, at, length) => add(new Uint8Array(get(i), at >>> 0, length >>> 0)),
    __wbg_newwithlength: (length) => add(new Uint8Array(length >>> 0)),
    __wbg_subarray: (i, from, to) => add(get(i).subarray(from >>> 0, to >>> 0)),
    __wbg_new_a12002a7f91c75be: (i) => add(new Uint8Array(get(i))),
    __wbg_new_405e22f390576ce2: () => add({}),
    __wbg_new_78feb108b6472713: () => add([]),
    __wbg_set_65595bdd868b3009: (to, from, at) => get(to).set(get(from), at >>> 0),
    __wbg_set_3f1d0b984ed272ed: (i, key, value) => { get(i)[get(key)] = get(value); },
    __wbg_crypto: (i) => add(get(i).crypto),
    __wbg_getRandomValues: (i, to) => { get(i).getRandomValues(get(to)); },
    __wbg_static_accessor_GLOBAL_THIS: () => add({ crypto: crypto.webcrypto }),
    __wbg_static_accessor_GLOBAL: () => 0,
    __wbg_static_accessor_WINDOW: () => 0,
    __wbg_static_accessor_SELF: () => 0,
};

const module = new WebAssembly.Module(process.argv[2] ? fs.readFileSync(process.argv[2]) : await download());
const wbg = {};
for (const { name } of WebAssembly.Module.imports(module)) {
    wbg[name] = imports[name] ?? imports[name.replace(/_[0-9a-f]{16}$/, "")] ?? (() => { throw new Error(`${name} isn't here`); });
}
wasm = new WebAssembly.Instance(module, { wbg }).exports;

/** Calls a function with byte arrays; null is an argument left out. Returns the address of the result. */
function call(name, ...args) {
    const result = wasm.__wbindgen_add_to_stack_pointer(-16);
    const flat = args.flatMap((data) => {
        if (data === null) return [0, 0];
        const at = wasm.__wbindgen_export_1(data.length, 1) >>> 0;
        memory().set(data, at);
        return [at, data.length];
    });
    wasm[name](result, ...flat);
    const [value, error, failed] = new Int32Array(wasm.memory.buffer.slice(result, result + 12));
    wasm.__wbindgen_add_to_stack_pointer(16);
    if (failed) throw new Error(`${name}: ${JSON.stringify(get(error)) ?? get(error)} ${get(error)}`);
    return value;
}
const field = (getter, at) => Buffer.from(get(wasm[getter](at)));
const pair = () => {
    const at = call("zprotoEd25519GenerateKeyPair");
    return { public: field("zprotoed25519keypair_publicKey", at), private: field("zprotoed25519keypair_privateKey", at) };
};

const cases = [];
for (const [title, first, texts] of [
    ["texts", "", ["xin chào", "a".repeat(5000)]],
    ["something in the first part", "made-up conversations", ["one message", ""]],
]) {
    const [phone, identity, ephemeral] = [pair(), pair(), pair()];
    const plain = Buffer.from(first);
    const meta = call("zprotoSync2CreateMetadataCipher", plain, phone.public, phone.private, identity.public, ephemeral.public, null);
    const metadata = field("zprotosyncmetadataencrypted_ciphertext", meta);
    const record = field("zprotosyncmetadataencrypted_sessionRecord", meta);
    // The module must understand itself, or the arguments are in the wrong order.
    const back = call("zprotoSync2DecryptMetadata", metadata, identity.public, identity.private, ephemeral.private, null, null);
    if (!field("zprotosyncmetadatadecrypted_plaintext", back).equals(plain)) throw new Error("the module doesn't read its own data");
    const messages = texts.map((message) => {
        const packed = message == "" ? Buffer.alloc(0) : zlib.zstdCompressSync(Buffer.from(message));
        const cipher = field("zprotosyncmessageencrypted_ciphertext", call("zprotoSync2EncryptMessage", packed, record));
        return { text: message, compressed: packed.toString("base64"), cipher: cipher.toString("base64") };
    });
    const b64 = (key) => ({ public: key.public.toString("base64"), private: key.private.toString("base64") });
    cases.push({ title, identity: b64(identity), ephemeral: b64(ephemeral), metadata: metadata.toString("base64"), plaintext: first, messages });
}
fs.writeFileSync(out, JSON.stringify(cases, null, 2) + "\n");
console.log(`${cases.length} cases in ${out}`);
