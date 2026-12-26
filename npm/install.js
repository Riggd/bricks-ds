'use strict';

const { execFile } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const http = require('node:http');
const https = require('node:https');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');
const { Duplex } = require('node:stream');
const { pipeline } = require('node:stream/promises');
const tls = require('node:tls');
const { promisify } = require('node:util');
const zlib = require('node:zlib');

const execFileAsync = promisify(execFile);

const DEFAULT_BASE_URL = 'https://github.com/Riggd/bricks-ds/releases/download';
const MAX_REDIRECTS = 10;
const REQUEST_TIMEOUT_MS = 30_000;
const REDIRECT_STATUS_CODES = new Set([301, 302, 307, 308]);

const PLATFORM_MAP = {
  linux: { goos: 'linux', ext: 'tar.gz', binaryName: 'bricks-ds' },
  darwin: { goos: 'darwin', ext: 'tar.gz', binaryName: 'bricks-ds' },
  win32: { goos: 'windows', ext: 'zip', binaryName: 'bricks-ds.exe' },
};

const ARCH_MAP = {
  x64: 'amd64',
  arm64: 'arm64',
};

function normalizeVersion(version) {
  if (typeof version !== 'string' || version.trim() === '') {
    throw new Error('Version must be a non-empty string.');
  }
  const normalized = version.trim().replace(/^v/, '');
  if (!normalized) {
    throw new Error(`Invalid version: "${version}".`);
  }
  return normalized;
}

function getPlatformTarget(platform = os.platform(), arch = os.arch()) {
  const platformInfo = PLATFORM_MAP[platform];
  if (!platformInfo) {
    throw new Error(
      `Unsupported platform: "${platform}". Supported platforms: ${Object.keys(PLATFORM_MAP).join(', ')}.`
    );
  }

  const goarch = ARCH_MAP[arch];
  if (!goarch) {
    throw new Error(
      `Unsupported architecture: "${arch}". Supported architectures: ${Object.keys(ARCH_MAP).join(', ')}.`
    );
  }

  return {
    platform,
    arch,
    goos: platformInfo.goos,
    goarch,
    ext: platformInfo.ext,
    binaryName: platformInfo.binaryName,
  };
}

function getArchiveName(version, target) {
  const normalized = normalizeVersion(version);
  return `bricks-ds_${normalized}_${target.goos}_${target.goarch}.${target.ext}`;
}

function getDownloadURL(version, filename, baseUrl = DEFAULT_BASE_URL) {
  const normalized = normalizeVersion(version);
  const cleanBase = String(baseUrl || DEFAULT_BASE_URL).replace(/\/+$/, '');
  return `${cleanBase}/v${normalized}/${filename}`;
}

function parseChecksums(content) {
  if (typeof content !== 'string') {
    throw new Error('Checksums content must be a string.');
  }

  const map = new Map();
  const lines = content.split(/\r?\n/);
  for (const rawLine of lines) {
    const line = rawLine.trim();
    if (!line || line.startsWith('#')) {
      continue;
    }
    const match = /^([a-fA-F0-9]{64})\s+\*?(.+)$/.exec(line);
    if (!match) {
      continue;
    }
    const hash = match[1].toLowerCase();
    const filename = match[2].trim().replace(/^\.\//, '');
    map.set(filename, hash);
  }
  return map;
}

function getExpectedChecksum(checksumsContent, archiveName) {
  const checksums = parseChecksums(checksumsContent);
  const expected = checksums.get(archiveName);
  if (!expected) {
    throw new Error(
      `Checksum for "${archiveName}" not found in checksums.txt.`
    );
  }
  return expected;
}

async function computeSha256(filePath) {
  const hash = crypto.createHash('sha256');
  const stream = fs.createReadStream(filePath);
  for await (const chunk of stream) {
    hash.update(chunk);
  }
  return hash.digest('hex');
}

async function verifyChecksum(filePath, expectedSha256) {
  const expected = String(expectedSha256 || '').trim().toLowerCase();
  if (!/^[a-f0-9]{64}$/.test(expected)) {
    throw new Error(`Invalid expected SHA-256 checksum: "${expectedSha256}".`);
  }

  const actual = await computeSha256(filePath);
  const expectedBuf = Buffer.from(expected, 'hex');
  const actualBuf = Buffer.from(actual, 'hex');

  if (!crypto.timingSafeEqual(expectedBuf, actualBuf)) {
    throw new Error(
      `SHA-256 checksum mismatch for ${path.basename(filePath)}: expected ${expected}, got ${actual}.`
    );
  }

  return actual;
}

// Reports whether a NO_PROXY list such as "localhost,.corp.example,host:8443"
// covers url. An entry also matches the subdomains of its host.
function bypassesProxy(url, noProxy) {
  const host = url.hostname.toLowerCase();
  const port = url.port || '443';

  return String(noProxy || '')
    .toLowerCase()
    .split(/[\s,]+/)
    .filter(Boolean)
    .some((entry) => {
      if (entry === '*') {
        return true;
      }
      const match = /^([^:]+|\[.+\]):(\d+)$/.exec(entry);
      if (match && match[2] !== port) {
        return false;
      }
      const name = (match ? match[1] : entry).replace(/^\*?\./, '');
      return host === name || host === `[${name}]` || host.endsWith(`.${name}`);
    });
}

// Returns the proxy to use for an HTTPS url, or null to connect directly. npm
// passes its own proxy settings to install scripts as npm_config_* variables.
function getProxy(url, env = process.env) {
  const raw =
    env.npm_config_https_proxy || env.https_proxy || env.HTTPS_PROXY || env.npm_config_proxy;
  const noProxy = env.npm_config_noproxy || env.no_proxy || env.NO_PROXY;
  if (url.protocol !== 'https:' || !raw || bypassesProxy(url, noProxy)) {
    return null;
  }

  // Leave the value out of errors, since it can contain a password.
  let proxy;
  try {
    proxy = new URL(raw.includes('://') ? raw : `http://${raw}`);
  } catch {
    throw new Error('The configured HTTPS proxy is not a valid URL.');
  }
  if (proxy.protocol !== 'http:' && proxy.protocol !== 'https:') {
    throw new Error(`Unsupported proxy protocol "${proxy.protocol}". Use an http or https proxy.`);
  }
  return proxy;
}

// Opens an HTTP CONNECT tunnel to the host of url. The proxy only sees the host
// name, because the caller starts TLS inside the tunnel.
function openTunnel(url, proxy, timeoutMs) {
  return new Promise((resolve, reject) => {
    const authority = `${url.hostname}:${url.port || 443}`;
    const headers = { Host: authority };
    if (proxy.username || proxy.password) {
      const credentials = `${decodeURIComponent(proxy.username)}:${decodeURIComponent(proxy.password)}`;
      headers['Proxy-Authorization'] = `Basic ${Buffer.from(credentials).toString('base64')}`;
    }

    const fail = (reason) =>
      reject(new Error(`Could not reach ${authority} through proxy ${proxy.host}: ${reason}`));

    const req = (proxy.protocol === 'https:' ? https : http).request({
      host: proxy.hostname.replace(/^\[|\]$/g, ''),
      port: proxy.port || (proxy.protocol === 'https:' ? 443 : 80),
      method: 'CONNECT',
      path: authority,
      headers,
      agent: false,
      timeout: timeoutMs,
    });
    req.on('timeout', () => req.destroy(new Error(`timed out after ${timeoutMs}ms`)));
    req.on('error', (err) => fail(err.message));
    req.on('response', (res) => {
      res.resume();
      fail(`HTTP ${res.statusCode}`);
    });
    req.on('connect', (res, socket) => {
      if (res.statusCode !== 200) {
        socket.destroy();
        fail(`HTTP ${res.statusCode} ${res.statusMessage || ''}`.trim());
        return;
      }
      socket.setTimeout(0);
      resolve(socket);
    });
    req.end();
  });
}

// Starts TLS in a tunnel to url, checking the certificate against its host.
function startTls(url, tunnel, timeoutMs) {
  const host = url.hostname.replace(/^\[|\]$/g, '');
  const socket = tls.connect({
    // The wrapper makes replies arrive through the event loop. Node.js refuses to
    // send a request on a network socket that already has unread data, which a
    // handshake reply can be when the proxy is fast.
    socket: Duplex.from({ readable: tunnel, writable: tunnel }),
    host,
    servername: net.isIP(host) ? '' : host,
  });
  socket.setTimeout(timeoutMs);
  return socket;
}

async function openHttpStream(urlString, options = {}) {
  let url;
  try {
    url = new URL(urlString);
  } catch (err) {
    throw new Error(`Invalid download URL "${urlString}": ${err.message}`);
  }

  const proxy = getProxy(url);
  const tunnel = proxy
    ? await openTunnel(url, proxy, options.timeoutMs ?? REQUEST_TIMEOUT_MS)
    : null;
  return requestStream(url, tunnel, options);
}

function requestStream(parsedUrl, tunnel, options) {
  const maxRedirects = options.maxRedirects ?? MAX_REDIRECTS;
  const timeoutMs = options.timeoutMs ?? REQUEST_TIMEOUT_MS;
  const redirectCount = options._redirectCount ?? 0;
  const urlString = parsedUrl.toString();

  return new Promise((resolve, reject) => {
    let client;
    if (parsedUrl.protocol === 'https:') {
      client = https;
    } else if (parsedUrl.protocol === 'http:') {
      client = http;
    } else {
      reject(new Error(`Unsupported URL protocol "${parsedUrl.protocol}".`));
      return;
    }

    const req = client.get(
      parsedUrl,
      {
        headers: {
          'User-Agent': 'bricks-ds-npm-installer',
          Accept: '*/*',
        },
        timeout: timeoutMs,
        ...(tunnel && { createConnection: () => startTls(parsedUrl, tunnel, timeoutMs) }),
      },
      (res) => {
        const status = res.statusCode ?? 0;

        if (REDIRECT_STATUS_CODES.has(status)) {
          const location = res.headers.location;
          res.resume();

          if (!location) {
            reject(
              new Error(`Redirect response (${status}) missing Location header for ${urlString}.`)
            );
            return;
          }
          if (redirectCount >= maxRedirects) {
            reject(
              new Error(`Exceeded maximum redirect limit (${maxRedirects}) fetching ${urlString}.`)
            );
            return;
          }

          let nextUrl;
          try {
            nextUrl = new URL(location, parsedUrl);
          } catch (err) {
            reject(new Error(`Invalid redirect Location "${location}": ${err.message}`));
            return;
          }
          // The checksums are fetched the same way as the archive, so they
          // prove nothing once someone on the network can rewrite both.
          if (parsedUrl.protocol === 'https:' && nextUrl.protocol !== 'https:') {
            reject(
              new Error(`Refusing insecure redirect from ${urlString} to ${nextUrl}.`)
            );
            return;
          }

          // From here on, only the next request matters, even if closing this
          // connection fails.
          resolve(
            openHttpStream(nextUrl.toString(), {
              maxRedirects,
              timeoutMs,
              _redirectCount: redirectCount + 1,
            })
          );
          return;
        }

        if (status < 200 || status >= 300) {
          res.resume();
          reject(
            new Error(`HTTP ${status} ${res.statusMessage || ''} while fetching ${urlString}`.trim())
          );
          return;
        }

        resolve({ response: res, finalUrl: urlString });
      }
    );

    req.on('timeout', () => {
      req.destroy(new Error(`Request timed out after ${timeoutMs}ms for ${urlString}.`));
    });

    req.on('error', (err) => {
      reject(err);
    });
  });
}

async function fetchText(urlString, options = {}) {
  const { response } = await openHttpStream(urlString, options);
  const chunks = [];
  for await (const chunk of response) {
    chunks.push(chunk);
  }
  return Buffer.concat(chunks).toString('utf8');
}

async function downloadFile(urlString, destPath, options = {}) {
  const { response } = await openHttpStream(urlString, options);
  const outStream = fs.createWriteStream(destPath);
  await pipeline(response, outStream);
}

function findFileRecursive(dir, targetName) {
  const entries = fs.readdirSync(dir, { withFileTypes: true });
  for (const entry of entries) {
    if (entry.isSymbolicLink()) {
      continue;
    }
    const fullPath = path.join(dir, entry.name);
    if (entry.isFile() && entry.name === targetName) {
      return fullPath;
    }
    if (entry.isDirectory()) {
      const nested = findFileRecursive(fullPath, targetName);
      if (nested) {
        return nested;
      }
    }
  }
  return null;
}

function parseOctal(buf, start, end) {
  const raw = buf.toString('utf8', start, end).replace(/\0.*$/, '').trim();
  if (!raw) {
    return 0;
  }
  return parseInt(raw, 8);
}

function extractTarGzFallback(archivePath, binaryName, destPath) {
  const gzData = fs.readFileSync(archivePath);
  const tarBuf = zlib.gunzipSync(gzData);
  let offset = 0;
  let paxPath = null;

  while (offset + 512 <= tarBuf.length) {
    const header = tarBuf.subarray(offset, offset + 512);
    offset += 512;

    if (header.every((b) => b === 0)) {
      break;
    }

    const nameField = header.toString('utf8', 0, 100).replace(/\0.*$/, '');
    const prefixField = header.toString('utf8', 345, 500).replace(/\0.*$/, '');
    const size = parseOctal(header, 124, 136);
    const typeFlag = String.fromCharCode(header[156] || 48);
    const fullName = paxPath || (prefixField ? `${prefixField}/${nameField}` : nameField);
    paxPath = null;

    const dataEnd = offset + size;
    if (dataEnd > tarBuf.length) {
      throw new Error('Truncated tar archive entry.');
    }
    const entryData = tarBuf.subarray(offset, dataEnd);
    const paddedSize = Math.ceil(size / 512) * 512;
    offset += paddedSize;

    if (typeFlag === 'x') {
      const paxText = entryData.toString('utf8');
      for (const line of paxText.split('\n')) {
        const eq = line.indexOf('=');
        if (eq !== -1 && line.slice(0, eq).endsWith(' path')) {
          paxPath = line.slice(eq + 1);
        }
      }
      continue;
    }

    if ((typeFlag === '0' || typeFlag === '\0') && path.posix.basename(fullName) === binaryName) {
      fs.writeFileSync(destPath, entryData);
      return;
    }
  }

  throw new Error(`Binary "${binaryName}" not found in archive ${path.basename(archivePath)}.`);
}

async function extractTarGz(archivePath, binaryName, destPath, workDir) {
  const extractDir = path.join(workDir, 'extract');
  fs.mkdirSync(extractDir, { recursive: true });

  try {
    await execFileAsync('tar', ['-xzf', archivePath, '-C', extractDir]);
    const extractedBinary = findFileRecursive(extractDir, binaryName);
    if (!extractedBinary) {
      throw new Error(`Binary "${binaryName}" not found in archive ${path.basename(archivePath)}.`);
    }
    fs.copyFileSync(extractedBinary, destPath);
  } catch (err) {
    if (err.code === 'ENOENT') {
      extractTarGzFallback(archivePath, binaryName, destPath);
      return;
    }
    throw err;
  }
}

function extractZip(archivePath, binaryName, destPath) {
  const buf = fs.readFileSync(archivePath);
  const minOffset = Math.max(0, buf.length - 65557);
  let eocdOffset = -1;

  for (let i = buf.length - 22; i >= minOffset; i -= 1) {
    if (buf.readUInt32LE(i) === 0x06054b50) {
      eocdOffset = i;
      break;
    }
  }

  if (eocdOffset === -1) {
    throw new Error(`Invalid zip archive: EOCD signature not found in ${path.basename(archivePath)}.`);
  }

  const totalEntries = buf.readUInt16LE(eocdOffset + 10);
  const cdOffset = buf.readUInt32LE(eocdOffset + 16);

  let offset = cdOffset;
  for (let i = 0; i < totalEntries; i += 1) {
    if (offset + 46 > buf.length || buf.readUInt32LE(offset) !== 0x02014b50) {
      throw new Error(`Invalid zip central directory header in ${path.basename(archivePath)}.`);
    }

    const compressionMethod = buf.readUInt16LE(offset + 10);
    const compressedSize = buf.readUInt32LE(offset + 20);
    const uncompressedSize = buf.readUInt32LE(offset + 24);
    const fileNameLen = buf.readUInt16LE(offset + 28);
    const extraLen = buf.readUInt16LE(offset + 30);
    const commentLen = buf.readUInt16LE(offset + 32);
    const localHeaderOffset = buf.readUInt32LE(offset + 42);

    const entryName = buf.toString('utf8', offset + 46, offset + 46 + fileNameLen);
    offset += 46 + fileNameLen + extraLen + commentLen;

    const normalizedName = entryName.replace(/\\/g, '/');
    if (normalizedName.endsWith('/') || path.posix.basename(normalizedName) !== binaryName) {
      continue;
    }

    if (localHeaderOffset + 30 > buf.length || buf.readUInt32LE(localHeaderOffset) !== 0x04034b50) {
      throw new Error(`Invalid zip local file header for "${entryName}".`);
    }

    const localNameLen = buf.readUInt16LE(localHeaderOffset + 26);
    const localExtraLen = buf.readUInt16LE(localHeaderOffset + 28);
    const dataStart = localHeaderOffset + 30 + localNameLen + localExtraLen;
    const dataEnd = dataStart + compressedSize;

    if (dataEnd > buf.length) {
      throw new Error(`Truncated zip entry data for "${entryName}".`);
    }

    const compressedData = buf.subarray(dataStart, dataEnd);
    let output;
    if (compressionMethod === 0) {
      output = compressedData;
    } else if (compressionMethod === 8) {
      output = zlib.inflateRawSync(compressedData);
    } else {
      throw new Error(`Unsupported zip compression method ${compressionMethod} for "${entryName}".`);
    }

    if (output.length !== uncompressedSize) {
      throw new Error(
        `Zip entry "${entryName}" size mismatch: expected ${uncompressedSize}, got ${output.length}.`
      );
    }

    fs.writeFileSync(destPath, output);
    return;
  }

  throw new Error(`Binary "${binaryName}" not found in archive ${path.basename(archivePath)}.`);
}

async function extractBinary(archivePath, target, destPath, workDir) {
  if (target.ext === 'tar.gz') {
    await extractTarGz(archivePath, target.binaryName, destPath, workDir);
    return;
  }
  if (target.ext === 'zip') {
    extractZip(archivePath, target.binaryName, destPath);
    return;
  }
  throw new Error(`Unsupported archive format: "${target.ext}".`);
}

async function install(options = {}) {
  const pkg = require('./package.json');
  const rawVersion = options.version ?? process.env.BRICKS_DS_VERSION ?? pkg.version;
  const version = normalizeVersion(rawVersion);
  const baseUrl = options.baseUrl ?? process.env.BRICKS_DS_DOWNLOAD_BASE_URL ?? DEFAULT_BASE_URL;
  const platform = options.platform ?? os.platform();
  const arch = options.arch ?? os.arch();
  const binDir = options.binDir ?? path.join(__dirname, 'bin');
  const logger = options.logger ?? console.error;
  const timeoutMs = options.timeoutMs ?? REQUEST_TIMEOUT_MS;
  const maxRedirects = options.maxRedirects ?? MAX_REDIRECTS;

  const target = getPlatformTarget(platform, arch);
  const archiveName = getArchiveName(version, target);
  const archiveUrl = getDownloadURL(version, archiveName, baseUrl);
  const checksumsUrl = getDownloadURL(version, 'checksums.txt', baseUrl);

  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'bricks-ds-'));
  try {
    logger(`Installing bricks-ds v${version} (${target.goos}/${target.goarch})...`);

    const checksumsContent = await fetchText(checksumsUrl, { timeoutMs, maxRedirects });
    const expectedSha256 = getExpectedChecksum(checksumsContent, archiveName);

    const archivePath = path.join(tmpDir, archiveName);
    await downloadFile(archiveUrl, archivePath, { timeoutMs, maxRedirects });
    await verifyChecksum(archivePath, expectedSha256);

    const stagedBinaryPath = path.join(tmpDir, `${target.binaryName}.staged`);
    await extractBinary(archivePath, target, stagedBinaryPath, tmpDir);

    fs.mkdirSync(binDir, { recursive: true });
    const finalBinaryPath = path.join(binDir, target.binaryName);
    fs.copyFileSync(stagedBinaryPath, finalBinaryPath);

    if (target.platform !== 'win32') {
      fs.chmodSync(finalBinaryPath, 0o755);
    }

    logger(`Installed bricks-ds binary to ${finalBinaryPath}`);
    return {
      binaryPath: finalBinaryPath,
      version,
      target,
      archiveName,
      sha256: expectedSha256,
    };
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
}

if (require.main === module) {
  install().catch((err) => {
    console.error(`bricks-ds postinstall failed: ${err.message}`);
    process.exit(1);
  });
}

module.exports = {
  DEFAULT_BASE_URL,
  MAX_REDIRECTS,
  normalizeVersion,
  getPlatformTarget,
  getArchiveName,
  getDownloadURL,
  parseChecksums,
  getExpectedChecksum,
  computeSha256,
  verifyChecksum,
  getProxy,
  openHttpStream,
  fetchText,
  downloadFile,
  extractTarGz,
  extractTarGzFallback,
  extractZip,
  extractBinary,
  install,
};
