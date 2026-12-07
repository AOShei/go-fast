'use strict';
// Tests of the package against a real gofast command: the one installed
// with it, or the one GOFAST_BINARY names. Run with `node --test` from a
// project where go-fast-docs is installed.

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync } = require('node:child_process');

const gofast = require('go-fast-docs');

// The command's test workbook, encrypted with the password "s3cret".
const ENCRYPTED = path.join(__dirname, '..', '..', 'cmd', 'gofast', 'testdata', 'encrypted.xlsx');

function tmp() {
  return fs.mkdtempSync(path.join(os.tmpdir(), 'gofast-'));
}

test('extract gives the model', async () => {
  const p = path.join(tmp(), 'a.md');
  fs.writeFileSync(p, '# Title\n\nSome **bold** text.\n');
  const doc = await gofast.extract(p);
  assert.equal(doc.source.format, 'md');
  const blocks = doc.parts[0].blocks;
  assert.deepEqual(blocks.map((b) => b.kind), ['heading', 'paragraph']);
  assert.equal(blocks[1].text, 'Some bold text.');
  assert.ok(!('spans' in blocks[1]));
  assert.ok('spans' in (await gofast.extract(p, { spans: true })).parts[0].blocks[1]);
});

test('extract gives Markdown and text', async () => {
  const p = path.join(tmp(), 'a.html');
  fs.writeFileSync(p, '<h1>Title</h1><p>Para.</p>');
  assert.equal(await gofast.extract(p, { format: 'markdown' }), '# Title\n\nPara.\n');
  assert.match(await gofast.extract(p, { format: 'text' }), /Para\./);
});

test('extractBytes', async () => {
  const doc = await gofast.extractBytes(Buffer.from('<p>From bytes.</p>'));
  assert.equal(doc.source.name, '-');
  assert.equal(doc.parts[0].blocks[0].text, 'From bytes.');
});

test('errors', async () => {
  const d = tmp();
  await assert.rejects(gofast.extract(path.join(d, 'missing.pdf')), gofast.NotFoundError);
  const bad = path.join(d, 'bad.pdf');
  fs.writeFileSync(bad, '%PDF-1.4 garbage');
  await assert.rejects(gofast.extract(bad), (e) => {
    assert.ok(e instanceof gofast.MalformedError && e instanceof gofast.ExtractError);
    assert.equal(e.kind, 'malformed');
    assert.equal(e.path, bad);
    assert.ok(e.detail);
    return true;
  });
  await assert.rejects(gofast.extract(bad, { noSuchOption: true }), TypeError);
  await assert.rejects(gofast.extract(bad, { format: 'xml' }), TypeError);
});

test('password', async () => {
  await assert.rejects(gofast.extract(ENCRYPTED), gofast.PasswordRequiredError);
  await assert.rejects(gofast.extract(ENCRYPTED, { password: 'wrong' }), gofast.WrongPasswordError);
  const doc = await gofast.extract(ENCRYPTED, { password: 's3cret' });
  assert.equal(doc.source.format, 'xlsx');
});

test('the password is not on the command line', () => {
  const { args, env } = gofast._command({ password: 's3cret' }, 1);
  assert.ok(!args.includes('s3cret'));
  assert.equal(env[gofast._PASSWORD_ENV], 's3cret');
});

test('extractMany', async () => {
  const d = tmp();
  fs.mkdirSync(path.join(d, 'd'));
  fs.writeFileSync(path.join(d, 'd', 'one.txt'), 'One.\n');
  fs.writeFileSync(path.join(d, 'd', 'two.txt'), 'Two.\n');
  const bad = path.join(d, 'bad.pdf');
  fs.writeFileSync(bad, '%PDF-1.4 garbage');
  // A zip with one stored member, in.txt: "In the zip.\n".
  const zip = path.join(d, 'a.zip');
  fs.writeFileSync(zip, storedZip('in.txt', Buffer.from('In the zip.\n')));
  const results = [];
  for await (const r of gofast.extractMany([path.join(d, 'd'), bad, path.join(d, 'missing.txt'), zip], { workers: 2 })) {
    results.push(r);
  }
  assert.deepEqual(results.map((r) => r.path), [
    path.join(d, 'd', 'one.txt'), path.join(d, 'd', 'two.txt'), bad, path.join(d, 'missing.txt'), `${zip}/in.txt`,
  ]);
  assert.deepEqual(results.map((r) => r.ok), [true, true, false, false, true]);
  assert.ok(results[2].error instanceof gofast.MalformedError);
  assert.ok(results[3].error instanceof gofast.NotFoundError);
  assert.equal(results[4].document.parts[0].blocks[0].text, 'In the zip.');
  const md = [];
  for await (const r of gofast.extractMany([path.join(d, 'd')], { format: 'markdown' })) md.push(r.document);
  assert.deepEqual(md, ['One.\n', 'Two.\n']);
  for await (const r of gofast.extractMany([])) assert.fail(`nothing expected, got ${r.path}`);
});

test('extractMany stops early', async () => {
  const d = tmp();
  for (let i = 0; i < 50; i++) fs.writeFileSync(path.join(d, `${String(i).padStart(2, '0')}.txt`), `File ${i}.\n`);
  for await (const r of gofast.extractMany([d], { workers: 1 })) {
    assert.ok(r.ok && r.path.endsWith('00.txt'));
    break; // stops the command
  }
});

test('several documents are refused by extract', async () => {
  const d = tmp();
  fs.writeFileSync(path.join(d, 'a.txt'), 'A.\n');
  fs.writeFileSync(path.join(d, 'b.txt'), 'B.\n');
  await assert.rejects(gofast.extract(d), /extractMany/);
});

test('ES modules see every name', async () => {
  const m = await import('go-fast-docs');
  for (const name of ['extract', 'extractBytes', 'extractMany', 'version', 'binaryPath', 'ExtractError',
    'NotFoundError', 'MalformedError', 'UnsupportedError', 'PasswordRequiredError', 'WrongPasswordError',
    'KeyRequiredError', 'LimitExceededError']) {
    assert.equal(typeof m[name], 'function', name);
  }
});

test('version and the command', () => {
  const v = gofast.version();
  assert.ok(v.startsWith('v') || v.startsWith('(devel)'), v);
  const bin = path.join(path.dirname(require.resolve('go-fast-docs/package.json')), 'bin', 'gofast.js');
  assert.equal(execFileSync(process.execPath, [bin, '-version'], { encoding: 'utf8' }).trim(), `gofast ${v}`);
});

// A zip archive of one member, stored (not compressed).
function storedZip(name, data) {
  const crc = crc32(data);
  const n = Buffer.from(name);
  const local = Buffer.alloc(30);
  local.writeUInt32LE(0x04034b50, 0); local.writeUInt16LE(10, 4);
  local.writeUInt32LE(crc, 14); local.writeUInt32LE(data.length, 18); local.writeUInt32LE(data.length, 22);
  local.writeUInt16LE(n.length, 26);
  const central = Buffer.alloc(46);
  central.writeUInt32LE(0x02014b50, 0); central.writeUInt16LE(20, 4); central.writeUInt16LE(10, 6);
  central.writeUInt32LE(crc, 16); central.writeUInt32LE(data.length, 20); central.writeUInt32LE(data.length, 24);
  central.writeUInt16LE(n.length, 28);
  const end = Buffer.alloc(22);
  end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(1, 8); end.writeUInt16LE(1, 10);
  end.writeUInt32LE(46 + n.length, 12); end.writeUInt32LE(30 + n.length + data.length, 16);
  return Buffer.concat([local, n, data, central, n, end]);
}

function crc32(buf) {
  let c = 0xffffffff;
  for (const b of buf) {
    c ^= b;
    for (let k = 0; k < 8; k++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1));
  }
  return (c ^ 0xffffffff) >>> 0;
}
