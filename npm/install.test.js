'use strict';

const assert = require('node:assert/strict');
const { execFile, execFileSync, spawnSync } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const http = require('node:http');
const https = require('node:https');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');
const { after, afterEach, before, describe, it } = require('node:test');
const { promisify } = require('node:util');
const zlib = require('node:zlib');

const {
  DEFAULT_BASE_URL,
  normalizeVersion,
  getPlatformTarget,
  getArchiveName,
  getDownloadURL,
  parseChecksums,
  getExpectedChecksum,
  verifyChecksum,
  getProxy,
  extractTarGzFallback,
  install,
} = require('./install');

const tempDirs = [];

function makeTempDir(prefix = 'bricks-ds-test-') {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), prefix));
  tempDirs.push(dir);
  return dir;
}

function sha256Buffer(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex');
}

function createZipBuffer(entryName, dataBuf) {
  const nameBuf = Buffer.from(entryName, 'utf8');
  const compressed = zlib.deflateRawSync(dataBuf);
  const crc = zlib.crc32(dataBuf);

  // Local file header (30 bytes + name)
  const localHeader = Buffer.alloc(30);
  localHeader.writeUInt32LE(0x04034b50, 0);
  localHeader.writeUInt16LE(20, 4); // version needed
  localHeader.writeUInt16LE(0, 6); // flags
  localHeader.writeUInt16LE(8, 8); // deflate
  localHeader.writeUInt16LE(0, 10); // mod time
  localHeader.writeUInt16LE(0, 12); // mod date
  localHeader.writeUInt32LE(crc >>> 0, 14);
  localHeader.writeUInt32LE(compressed.length, 18);
  localHeader.writeUInt32LE(dataBuf.length, 22);
  localHeader.writeUInt16LE(nameBuf.length, 26);
  localHeader.writeUInt16LE(0, 28); // extra length

  const localOffset = 0;
  const cdOffset = localHeader.length + nameBuf.length + compressed.length;

  // Central directory header (46 bytes + name)
  const cdHeader = Buffer.alloc(46);
  cdHeader.writeUInt32LE(0x02014b50, 0);
  cdHeader.writeUInt16LE(20, 4); // version made by
  cdHeader.writeUInt16LE(20, 6); // version needed
  cdHeader.writeUInt16LE(0, 8); // flags
  cdHeader.writeUInt16LE(8, 10); // deflate
  cdHeader.writeUInt16LE(0, 12); // mod time
  cdHeader.writeUInt16LE(0, 14); // mod date
  cdHeader.writeUInt32LE(crc >>> 0, 16);
  cdHeader.writeUInt32LE(compressed.length, 20);
  cdHeader.writeUInt32LE(dataBuf.length, 24);
  cdHeader.writeUInt16LE(nameBuf.length, 28);
  cdHeader.writeUInt16LE(0, 30); // extra length
  cdHeader.writeUInt16LE(0, 32); // comment length
  cdHeader.writeUInt16LE(0, 34); // disk number
  cdHeader.writeUInt16LE(0, 36); // internal attrs
  cdHeader.writeUInt32LE(0, 38); // external attrs
  cdHeader.writeUInt32LE(localOffset, 42);

  const cdSize = cdHeader.length + nameBuf.length;

  // End of central directory (22 bytes)
  const eocd = Buffer.alloc(22);
  eocd.writeUInt32LE(0x06054b50, 0);
  eocd.writeUInt16LE(0, 4); // disk
  eocd.writeUInt16LE(0, 6); // cd disk
  eocd.writeUInt16LE(1, 8); // entries on disk
  eocd.writeUInt16LE(1, 10); // total entries
  eocd.writeUInt32LE(cdSize, 12);
  eocd.writeUInt32LE(cdOffset, 16);
  eocd.writeUInt16LE(0, 20); // comment length

  return Buffer.concat([localHeader, nameBuf, compressed, cdHeader, nameBuf, eocd]);
}

function startServer(handler) {
  return new Promise((resolve, reject) => {
    const server = http.createServer(handler);
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const addr = server.address();
      resolve({
        server,
        baseUrl: `http://127.0.0.1:${addr.port}`,
        close: () => new Promise((res) => server.close(res)),
      });
    });
  });
}

afterEach(() => {
  while (tempDirs.length > 0) {
    const dir = tempDirs.pop();
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

describe('version and URL helpers', () => {
  it('normalizes version strings with or without v prefix', () => {
    assert.equal(normalizeVersion('0.1.0'), '0.1.0');
    assert.equal(normalizeVersion('v0.1.0'), '0.1.0');
    assert.equal(normalizeVersion('  v1.2.3-rc.1  '), '1.2.3-rc.1');
    assert.throws(() => normalizeVersion(''), /non-empty/);
    assert.throws(() => normalizeVersion('v'), /Invalid version/);
  });

  it('maps supported platforms and architectures accurately', () => {
    assert.deepEqual(getPlatformTarget('linux', 'x64'), {
      platform: 'linux',
      arch: 'x64',
      goos: 'linux',
      goarch: 'amd64',
      ext: 'tar.gz',
      binaryName: 'bricks-ds',
    });

    assert.deepEqual(getPlatformTarget('darwin', 'arm64'), {
      platform: 'darwin',
      arch: 'arm64',
      goos: 'darwin',
      goarch: 'arm64',
      ext: 'tar.gz',
      binaryName: 'bricks-ds',
    });

    assert.deepEqual(getPlatformTarget('win32', 'x64'), {
      platform: 'win32',
      arch: 'x64',
      goos: 'windows',
      goarch: 'amd64',
      ext: 'zip',
      binaryName: 'bricks-ds.exe',
    });
  });

  it('throws clear errors on unsupported platforms and architectures', () => {
    assert.throws(() => getPlatformTarget('freebsd', 'x64'), /Unsupported platform: "freebsd"/);
    assert.throws(() => getPlatformTarget('linux', 'ia32'), /Unsupported architecture: "ia32"/);
  });

  it('builds archive names and download URLs matching GoReleaser', () => {
    const target = getPlatformTarget('linux', 'arm64');
    const archive = getArchiveName('v0.2.0', target);
    assert.equal(archive, 'bricks-ds_0.2.0_linux_arm64.tar.gz');
    assert.equal(
      getDownloadURL('0.2.0', archive),
      `${DEFAULT_BASE_URL}/v0.2.0/bricks-ds_0.2.0_linux_arm64.tar.gz`
    );
    assert.equal(
      getDownloadURL('v0.2.0', 'checksums.txt', 'http://localhost:8080/mirror///'),
      'http://localhost:8080/mirror/v0.2.0/checksums.txt'
    );
  });
});

describe('checksum parsing and verification', () => {
  it('parses checksums.txt and looks up archive hashes', () => {
    const hashA = 'a'.repeat(64);
    const hashB = 'B'.repeat(64);
    const content = [
      '# generated by goreleaser',
      `${hashA}  bricks-ds_0.1.0_linux_amd64.tar.gz`,
      `${hashB} *./bricks-ds_0.1.0_windows_amd64.zip`,
      '',
    ].join('\n');

    const map = parseChecksums(content);
    assert.equal(map.size, 2);
    assert.equal(getExpectedChecksum(content, 'bricks-ds_0.1.0_linux_amd64.tar.gz'), hashA);
    assert.equal(
      getExpectedChecksum(content, 'bricks-ds_0.1.0_windows_amd64.zip'),
      hashB.toLowerCase()
    );
    assert.throws(
      () => getExpectedChecksum(content, 'missing.tar.gz'),
      /Checksum for "missing.tar.gz" not found/
    );
  });

  it('verifies matching checksums and rejects mismatches', async () => {
    const dir = makeTempDir();
    const filePath = path.join(dir, 'sample.bin');
    const data = Buffer.from('bricks-ds test payload\n');
    fs.writeFileSync(filePath, data);

    const expected = sha256Buffer(data);
    const actual = await verifyChecksum(filePath, expected);
    assert.equal(actual, expected);

    const wrong = '0'.repeat(64);
    await assert.rejects(() => verifyChecksum(filePath, wrong), /SHA-256 checksum mismatch/);
  });
});

describe('end-to-end install integration', () => {
  it('downloads tar.gz across HTTP redirect, verifies SHA-256, extracts binary, and sets 0755', async () => {
    const workDir = makeTempDir();
    const srcDir = path.join(workDir, 'src');
    const binDir = path.join(workDir, 'bin');
    fs.mkdirSync(srcDir, { recursive: true });

    const binaryPayload = '#!/bin/sh\necho bricks-ds-ok\n';
    const srcBinary = path.join(srcDir, 'bricks-ds');
    fs.writeFileSync(srcBinary, binaryPayload, { mode: 0o644 });

    const archiveName = 'bricks-ds_0.1.0_linux_amd64.tar.gz';
    const archivePath = path.join(workDir, archiveName);
    execFileSync('tar', ['-czf', archivePath, '-C', srcDir, 'bricks-ds']);

    const archiveBytes = fs.readFileSync(archivePath);
    const archiveHash = sha256Buffer(archiveBytes);
    const checksumsText = `${archiveHash}  ${archiveName}\n`;

    const srv = await startServer((req, res) => {
      if (req.url === '/v0.1.0/checksums.txt') {
        res.writeHead(200, { 'Content-Type': 'text/plain' });
        res.end(checksumsText);
        return;
      }
      if (req.url === `/v0.1.0/${archiveName}`) {
        res.writeHead(302, { Location: `/cdn/${archiveName}` });
        res.end();
        return;
      }
      if (req.url === `/cdn/${archiveName}`) {
        res.writeHead(200, { 'Content-Type': 'application/gzip' });
        res.end(archiveBytes);
        return;
      }
      res.writeHead(404);
      res.end('not found');
    });

    try {
      const result = await install({
        version: '0.1.0',
        baseUrl: srv.baseUrl,
        platform: 'linux',
        arch: 'x64',
        binDir,
        logger: () => {},
      });

      const expectedDest = path.join(binDir, 'bricks-ds');
      assert.equal(result.binaryPath, expectedDest);
      assert.equal(fs.readFileSync(expectedDest, 'utf8'), binaryPayload);

      const stat = fs.statSync(expectedDest);
      assert.equal(stat.mode & 0o777, 0o755);

      // Verify pure-JS tar.gz fallback also extracts the same archive cleanly.
      const fallbackOut = path.join(workDir, 'fallback-bin');
      extractTarGzFallback(archivePath, 'bricks-ds', fallbackOut);
      assert.equal(fs.readFileSync(fallbackOut, 'utf8'), binaryPayload);
    } finally {
      await srv.close();
    }
  });

  it('extracts Windows .zip archives via pure-JS zip extractor', async () => {
    const workDir = makeTempDir();
    const binDir = path.join(workDir, 'win-bin');

    const exePayload = Buffer.from('MZ-fake-bricks-ds-windows-binary');
    const archiveName = 'bricks-ds_0.1.0_windows_amd64.zip';
    const zipBytes = createZipBuffer('bricks-ds.exe', exePayload);
    const zipHash = sha256Buffer(zipBytes);
    const checksumsText = `${zipHash}  ${archiveName}\n`;

    const srv = await startServer((req, res) => {
      if (req.url === '/v0.1.0/checksums.txt') {
        res.writeHead(200, { 'Content-Type': 'text/plain' });
        res.end(checksumsText);
        return;
      }
      if (req.url === `/v0.1.0/${archiveName}`) {
        res.writeHead(307, { Location: `/assets/${archiveName}` });
        res.end();
        return;
      }
      if (req.url === `/assets/${archiveName}`) {
        res.writeHead(200, { 'Content-Type': 'application/zip' });
        res.end(zipBytes);
        return;
      }
      res.writeHead(404);
      res.end('not found');
    });

    try {
      const result = await install({
        version: '0.1.0',
        baseUrl: srv.baseUrl,
        platform: 'win32',
        arch: 'x64',
        binDir,
        logger: () => {},
      });

      const expectedDest = path.join(binDir, 'bricks-ds.exe');
      assert.equal(result.binaryPath, expectedDest);
      assert.deepEqual(fs.readFileSync(expectedDest), exePayload);
    } finally {
      await srv.close();
    }
  });

  it('fails cleanly on SHA-256 checksum mismatch and leaves binDir empty', async () => {
    const workDir = makeTempDir();
    const srcDir = path.join(workDir, 'src');
    const binDir = path.join(workDir, 'bin');
    fs.mkdirSync(srcDir, { recursive: true });
    fs.writeFileSync(path.join(srcDir, 'bricks-ds'), 'legit-binary');

    const archiveName = 'bricks-ds_0.1.0_linux_amd64.tar.gz';
    const archivePath = path.join(workDir, archiveName);
    execFileSync('tar', ['-czf', archivePath, '-C', srcDir, 'bricks-ds']);
    const archiveBytes = fs.readFileSync(archivePath);

    const wrongHash = 'f'.repeat(64);
    const checksumsText = `${wrongHash}  ${archiveName}\n`;

    const srv = await startServer((req, res) => {
      if (req.url === '/v0.1.0/checksums.txt') {
        res.writeHead(200);
        res.end(checksumsText);
        return;
      }
      if (req.url === `/v0.1.0/${archiveName}`) {
        res.writeHead(200);
        res.end(archiveBytes);
        return;
      }
      res.writeHead(404);
      res.end();
    });

    try {
      await assert.rejects(
        () =>
          install({
            version: '0.1.0',
            baseUrl: srv.baseUrl,
            platform: 'linux',
            arch: 'x64',
            binDir,
            logger: () => {},
          }),
        /SHA-256 checksum mismatch/
      );
      assert.equal(fs.existsSync(path.join(binDir, 'bricks-ds')), false);
    } finally {
      await srv.close();
    }
  });

  it('respects BRICKS_DS_VERSION and BRICKS_DS_DOWNLOAD_BASE_URL environment overrides', async () => {
    const workDir = makeTempDir();
    const srcDir = path.join(workDir, 'src');
    const binDir = path.join(workDir, 'bin');
    fs.mkdirSync(srcDir, { recursive: true });
    fs.writeFileSync(path.join(srcDir, 'bricks-ds'), 'env-override-binary');

    const archiveName = 'bricks-ds_9.9.9_linux_amd64.tar.gz';
    const archivePath = path.join(workDir, archiveName);
    execFileSync('tar', ['-czf', archivePath, '-C', srcDir, 'bricks-ds']);
    const archiveBytes = fs.readFileSync(archivePath);
    const checksumsText = `${sha256Buffer(archiveBytes)}  ${archiveName}\n`;

    const srv = await startServer((req, res) => {
      if (req.url === '/v9.9.9/checksums.txt') {
        res.writeHead(200);
        res.end(checksumsText);
        return;
      }
      if (req.url === `/v9.9.9/${archiveName}`) {
        res.writeHead(200);
        res.end(archiveBytes);
        return;
      }
      res.writeHead(404);
      res.end();
    });

    const prevVersion = process.env.BRICKS_DS_VERSION;
    const prevBaseUrl = process.env.BRICKS_DS_DOWNLOAD_BASE_URL;
    process.env.BRICKS_DS_VERSION = 'v9.9.9';
    process.env.BRICKS_DS_DOWNLOAD_BASE_URL = srv.baseUrl;

    try {
      const result = await install({
        platform: 'linux',
        arch: 'x64',
        binDir,
        logger: () => {},
      });
      assert.equal(result.version, '9.9.9');
      assert.equal(fs.readFileSync(result.binaryPath, 'utf8'), 'env-override-binary');
    } finally {
      if (prevVersion === undefined) {
        delete process.env.BRICKS_DS_VERSION;
      } else {
        process.env.BRICKS_DS_VERSION = prevVersion;
      }
      if (prevBaseUrl === undefined) {
        delete process.env.BRICKS_DS_DOWNLOAD_BASE_URL;
      } else {
        process.env.BRICKS_DS_DOWNLOAD_BASE_URL = prevBaseUrl;
      }
      await srv.close();
    }
  });

  it('rejects excessive redirect loops and HTTP error statuses', async () => {
    const workDir = makeTempDir();
    const binDir = path.join(workDir, 'bin');

    const srv = await startServer((req, res) => {
      if (req.url === '/v0.1.0/checksums.txt') {
        res.writeHead(302, { Location: '/v0.1.0/checksums.txt' });
        res.end();
        return;
      }
      res.writeHead(404, 'Not Found');
      res.end();
    });

    try {
      await assert.rejects(
        () =>
          install({
            version: '0.1.0',
            baseUrl: srv.baseUrl,
            platform: 'linux',
            arch: 'x64',
            binDir,
            maxRedirects: 3,
            logger: () => {},
          }),
        /Exceeded maximum redirect limit/
      );
    } finally {
      await srv.close();
    }
  });
});

describe('getProxy', () => {
  const target = new URL('https://github.com/x');
  const proxyFor = (env, url = target) => getProxy(url, env)?.href ?? null;

  it('reads proxy settings from npm and the environment', () => {
    assert.equal(proxyFor({}), null);
    assert.equal(proxyFor({ HTTPS_PROXY: 'http://env:1' }), 'http://env:1/');
    assert.equal(proxyFor({ https_proxy: 'env:1' }), 'http://env:1/');
    assert.equal(
      proxyFor({ npm_config_https_proxy: 'http://npm:1', HTTPS_PROXY: 'http://env:1' }),
      'http://npm:1/'
    );
    assert.equal(proxyFor({ npm_config_proxy: 'http://npm:1' }), 'http://npm:1/');
    assert.equal(proxyFor({ HTTPS_PROXY: 'http://env:1' }, new URL('http://github.com/x')), null);
  });

  it('honors NO_PROXY', () => {
    const bypassed = (NO_PROXY, url) =>
      proxyFor({ HTTPS_PROXY: 'http://env:1', NO_PROXY }, url) === null;

    for (const list of ['*', 'github.com', 'a.com, GitHub.com', '.github.com', 'github.com:443']) {
      assert.ok(bypassed(list), list);
    }
    assert.ok(bypassed('github.com', new URL('https://api.github.com/x')));
    assert.ok(bypassed('*.github.com', new URL('https://api.github.com/x')));
    assert.ok(bypassed('::1', new URL('https://[::1]/x')));
    for (const list of ['', 'hub.com', 'github.com:8443', 'api.github.com', '::1']) {
      assert.ok(!bypassed(list), list);
    }
  });

  it('rejects unusable proxies without printing their password', () => {
    assert.throws(() => proxyFor({ HTTPS_PROXY: 'socks5://u:hunter2@p:1' }), (err) => {
      assert.match(err.message, /Unsupported proxy protocol "socks5:"/);
      assert.doesNotMatch(err.message, /hunter2/);
      return true;
    });
    assert.throws(() => proxyFor({ HTTPS_PROXY: 'http://u:hunter2@p:bad' }), (err) => {
      assert.match(err.message, /not a valid URL/);
      assert.doesNotMatch(err.message, /hunter2/);
      return true;
    });
  });
});

describe('HTTPS downloads', () => {
  const testdata = path.join(__dirname, 'testdata');
  let httpHits = 0;
  let connects = [];
  let httpServer;
  let httpsServer;
  let proxyServer;
  let proxyPort;
  let baseUrl;

  const listen = (server) =>
    new Promise((resolve) => {
      server.listen(0, '127.0.0.1', () => resolve(server.address().port));
    });

  // Fetches in a child process, because Node reads the extra CA at startup.
  async function fetchInChild(urlPath, env = {}) {
    connects = [];
    const script =
      "require('./install').fetchText(process.argv[1], { timeoutMs: 5000 })" +
      '.then((t) => console.log(t), (e) => { console.error(e.message); process.exit(1); })';
    const cleanEnv = Object.fromEntries(
      Object.entries(process.env).filter(([name]) => !/proxy/i.test(name))
    );
    try {
      const { stdout } = await promisify(execFile)(
        process.execPath,
        ['-e', script, `${baseUrl}${urlPath}`],
        {
          cwd: __dirname,
          timeout: 20_000,
          env: {
            ...cleanEnv,
            NODE_EXTRA_CA_CERTS: path.join(testdata, 'localhost.crt'),
            ...env,
          },
        }
      );
      return { ok: true, output: stdout.trim() };
    } catch (err) {
      return { ok: false, output: String(err.stderr).trim() };
    }
  }

  before(async () => {
    httpServer = http.createServer((req, res) => {
      httpHits += 1;
      res.end('insecure');
    });
    const httpPort = await listen(httpServer);

    httpsServer = https.createServer(
      {
        key: fs.readFileSync(path.join(testdata, 'localhost.key')),
        cert: fs.readFileSync(path.join(testdata, 'localhost.crt')),
      },
      (req, res) => {
        const redirects = {
          '/downgrade': `http://127.0.0.1:${httpPort}/`,
          '/secure-redirect': '/ok',
        };
        if (redirects[req.url]) {
          res.writeHead(302, { Location: redirects[req.url] });
          res.end();
          return;
        }
        res.end('secure');
      }
    );
    baseUrl = `https://localhost:${await listen(httpsServer)}`;

    proxyServer = http.createServer();
    proxyServer.on('connect', (req, client, head) => {
      connects.push({ target: req.url, auth: req.headers['proxy-authorization'] });
      client.on('error', () => {});
      if (req.headers['proxy-authorization'] === undefined) {
        client.end('HTTP/1.1 407 Proxy Authentication Required\r\n\r\n');
        return;
      }
      const upstream = net.connect(Number(req.url.split(':')[1]), '127.0.0.1', () => {
        client.write('HTTP/1.1 200 Connection Established\r\n\r\n');
        upstream.write(head);
        upstream.pipe(client).pipe(upstream);
      });
      upstream.on('error', () => client.destroy());
    });
    proxyPort = await listen(proxyServer);
  });

  after(() => {
    for (const server of [httpServer, httpsServer, proxyServer]) {
      server.close();
    }
  });

  it('follows HTTPS redirects but refuses a downgrade to HTTP', async () => {
    assert.deepEqual(await fetchInChild('/secure-redirect'), { ok: true, output: 'secure' });

    const downgrade = await fetchInChild('/downgrade');
    assert.equal(downgrade.ok, false);
    assert.match(downgrade.output, /Refusing insecure redirect/);
    assert.equal(httpHits, 0);
  });

  it('tunnels every request through an authenticated proxy', async () => {
    const result = await fetchInChild('/secure-redirect', {
      HTTPS_PROXY: `http://us%40er:p%3Ass@127.0.0.1:${proxyPort}`,
    });
    assert.deepEqual(result, { ok: true, output: 'secure' });

    const expected = {
      target: new URL(baseUrl).host,
      auth: `Basic ${Buffer.from('us@er:p:ss').toString('base64')}`,
    };
    assert.deepEqual(connects, [expected, expected]);
  });

  it('connects directly to hosts in NO_PROXY', async () => {
    const result = await fetchInChild('/ok', {
      HTTPS_PROXY: `http://127.0.0.1:${proxyPort}`,
      NO_PROXY: 'localhost',
    });
    assert.deepEqual(result, { ok: true, output: 'secure' });
    assert.deepEqual(connects, []);
  });

  it('reports a proxy that refuses the connection', async () => {
    const result = await fetchInChild('/ok', { HTTPS_PROXY: `http://127.0.0.1:${proxyPort}` });
    assert.equal(result.ok, false);
    assert.match(result.output, /through proxy 127\.0\.0\.1:\d+: HTTP 407/);
  });

  it('still verifies the server certificate through a proxy', async () => {
    const result = await fetchInChild('/ok', {
      HTTPS_PROXY: `http://u:p@127.0.0.1:${proxyPort}`,
      NODE_EXTRA_CA_CERTS: '',
    });
    assert.equal(result.ok, false);
    assert.match(result.output, /self.signed certificate/);
  });
});

describe('cli.js wrapper shim', () => {
  it('writes an error to stderr and exits 1 when the native binary is missing', () => {
    const shimPath = path.join(__dirname, 'cli.js');
    const binaryName = process.platform === 'win32' ? 'bricks-ds.exe' : 'bricks-ds';
    const expectedBin = path.join(__dirname, 'bin', binaryName);
    if (fs.existsSync(expectedBin)) {
      return;
    }

    const res = spawnSync(process.execPath, [shimPath], { encoding: 'utf8' });
    assert.equal(res.status, 1);
    assert.equal(res.stdout, '');
    assert.match(res.stderr, /bricks-ds binary not found/);
  });
});
