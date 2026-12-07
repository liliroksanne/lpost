// Package services implements BER-TLV EMV sale data generation and a persistent sandboxed Node.js VM runner for programmable Variable Pool scripts.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"lpost/internal/models"
)

var globalEMVAtcSeq uint64

// EncodeEMVTLV formats a single BER-TLV tag with exact 1-, 2-, or 3-byte length prefix and uppercase hex value.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func EncodeEMVTLV(tag, hexValue string) string {
	cleanTag := strings.ToUpper(strings.TrimSpace(tag))
	cleanVal := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(hexValue), " ", ""))
	if cleanTag == "" {
		return ""
	}
	if len(cleanVal)%2 != 0 {
		cleanVal = "0" + cleanVal
	}
	byteLen := len(cleanVal) / 2
	var lenHex string
	switch {
	case byteLen < 0x80:
		lenHex = fmt.Sprintf("%02X", byteLen)
	case byteLen <= 0xFF:
		lenHex = fmt.Sprintf("81%02X", byteLen)
	default:
		lenHex = fmt.Sprintf("82%04X", byteLen)
	}
	return cleanTag + lenHex + cleanVal
}

// FormatEMVAmountBCD converts a human decimal amount (e.g. "100.00", "250.5", "45") or 12-digit BCD into 12-digit Tag 9F02 BCD.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func FormatEMVAmountBCD(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "000000010000" // 100.00 default approved test sale
	}
	if len(s) == 12 && isAllDigits(s) {
		return s
	}
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimPrefix(s, "$")
	parts := strings.SplitN(s, ".", 2)
	wholeStr := strings.TrimSpace(parts[0])
	if wholeStr == "" {
		wholeStr = "0"
	}
	whole, err := strconv.ParseInt(wholeStr, 10, 64)
	if err != nil || whole < 0 {
		return "000000010000"
	}
	cents := int64(0)
	if len(parts) == 2 {
		frac := strings.TrimSpace(parts[1])
		if len(frac) == 1 {
			frac += "0"
		} else if len(frac) > 2 {
			frac = frac[:2]
		}
		if c, cErr := strconv.ParseInt(frac, 10, 64); cErr == nil && c >= 0 {
			cents = c
		}
	}
	totalCents := whole*100 + cents
	return fmt.Sprintf("%012d", totalCents)
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func randomHexBytes(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return strings.ToUpper(hex.EncodeToString(buf))
}

func normalizeEMVCode4(raw, fallback string) string {
	s := strings.TrimSpace(raw)
	if s == "" || !isAllDigits(s) {
		return fallback
	}
	if len(s) < 4 {
		return strings.Repeat("0", 4-len(s)) + s
	}
	if len(s) > 4 {
		return s[len(s)-4:]
	}
	return s
}

// GenerateEMVApprovedSaleTLV generates a complete uppercase hex BER-TLV payload with all standard EMV tags required to approve a chip/contactless sale.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func GenerateEMVApprovedSaleTLV(adv *models.SchemaFieldAdvanced) string {
	var amountRaw, currency, country, aid, cvm, prefix string
	if adv != nil {
		amountRaw = adv.EMVAmount
		currency = adv.EMVCurrency
		country = adv.EMVCountry
		aid = strings.ToUpper(strings.TrimSpace(adv.EMVAID))
		cvm = strings.ToUpper(strings.TrimSpace(adv.EMVCVM))
		prefix = adv.Prefix
	}
	amountBCD := FormatEMVAmountBCD(amountRaw)
	currencyCode := normalizeEMVCode4(currency, "0484") // MXN
	countryCode := normalizeEMVCode4(country, "0484")   // MX
	if aid == "" {
		aid = "A0000000031010" // Visa Credit/Debit
	}
	if cvm == "" {
		cvm = "420300" // Enciphered PIN verified online
	}

	now := time.Now()
	txDate := now.Format("060102") // YYMMDD
	seq := atomic.AddUint64(&globalEMVAtcSeq, 1)
	atc := fmt.Sprintf("%04X", (seq%0xFFFE)+1)
	tsc := fmt.Sprintf("%08d", seq%100000000)

	arqc := randomHexBytes(8)
	unpredNum := randomHexBytes(4)
	ifdSerial := strings.ToUpper(hex.EncodeToString([]byte(fmt.Sprintf("LP%06d", seq%1000000))))

	// Standard Visa / Mastercard Issuer Application Data (9F10) indicating ARQC generation.
	iad := "06010A03A00000"
	if strings.HasPrefix(aid, "A000000004") {
		iad = "0110A00003220000000000000000000000FF"
	}

	var b strings.Builder
	tags := [][2]string{
		{"9F26", arqc},          // Application Cryptogram (ARQC)
		{"9F27", "80"},          // Cryptogram Information Data (ARQC)
		{"9F10", iad},           // Issuer Application Data
		{"9F37", unpredNum},     // Unpredictable Number
		{"9F36", atc},           // Application Transaction Counter (ATC)
		{"95", "0000008000"},    // Terminal Verification Results (TVR)
		{"9A", txDate},          // Transaction Date (YYMMDD)
		{"9C", "00"},            // Transaction Type (Purchase / Goods & Services)
		{"9F02", amountBCD},     // Amount, Authorized (Numeric BCD 6 bytes)
		{"5F2A", currencyCode},  // Transaction Currency Code
		{"82", "1980"},          // Application Interchange Profile (AIP)
		{"9F1A", countryCode},   // Terminal Country Code
		{"9F03", "000000000000"},// Amount, Other
		{"9F33", "E0F8C8"},      // Terminal Capabilities
		{"9F34", cvm},           // Cardholder Verification Method (CVM) Results
		{"9F35", "22"},          // Terminal Type (Attended Online/Offline)
		{"9F1E", ifdSerial},     // IFD Serial Number
		{"84", aid},             // Dedicated File (DF) Name / AID
		{"9F09", "0002"},        // Application Version Number
		{"9F41", tsc},           // Transaction Sequence Counter
		{"5F34", "01"},          // Application PAN Sequence Number
	}
	for _, pair := range tags {
		b.WriteString(EncodeEMVTLV(pair[0], pair[1]))
	}
	return prefix + b.String()
}

// jsWorkerScript powers a long-lived sandboxed Node.js VM worker for programmable Variable Pool scripts.
const jsWorkerScript = `
const readline = require('node:readline');
const vm = require('node:vm');
const crypto = require('node:crypto');

let emvSeq = 1;

function tlv(tag, hexVal) {
  const t = String(tag || '').trim().toUpperCase();
  let v = String(hexVal || '').replace(/\s+/g, '').toUpperCase();
  if (!t) return '';
  if (v.length % 2 !== 0) v = '0' + v;
  const n = v.length / 2;
  let l;
  if (n < 0x80) l = n.toString(16).padStart(2, '0').toUpperCase();
  else if (n <= 0xff) l = '81' + n.toString(16).padStart(2, '0').toUpperCase();
  else l = '82' + n.toString(16).padStart(4, '0').toUpperCase();
  return t + l + v;
}

function formatAmountBCD(raw) {
  const s = String(raw ?? '100.00').trim().replace(/,/g, '').replace(/^\$/, '');
  if (/^\d{12}$/.test(s)) return s;
  const parts = s.split('.');
  const whole = Math.max(0, parseInt(parts[0] || '0', 10) || 0);
  let frac = (parts[1] || '00').slice(0, 2).padEnd(2, '0');
  const cents = Math.max(0, parseInt(frac, 10) || 0);
  return String(whole * 100 + cents).padStart(12, '0');
}

function emv(opts = {}) {
  const amount = formatAmountBCD(opts.amount ?? '100.00');
  const currency = String(opts.currency || '0484').padStart(4, '0').slice(-4);
  const country = String(opts.country || '0484').padStart(4, '0').slice(-4);
  const aid = String(opts.aid || 'A0000000031010').toUpperCase();
  const cvm = String(opts.cvm || '420300').toUpperCase();
  const tvr = String(opts.tvr || '0000008000').toUpperCase();
  const aip = String(opts.aip || '1980').toUpperCase();
  const now = new Date();
  const yy = String(now.getFullYear() % 100).padStart(2, '0');
  const mm = String(now.getMonth() + 1).padStart(2, '0');
  const dd = String(now.getDate()).padStart(2, '0');
  const seq = emvSeq++;
  const atc = ((seq % 0xfffe) + 1).toString(16).padStart(4, '0').toUpperCase();
  const tsc = String(seq % 100000000).padStart(8, '0');
  const arqc = crypto.randomBytes(8).toString('hex').toUpperCase();
  const unpred = crypto.randomBytes(4).toString('hex').toUpperCase();
  const ifd = Buffer.from('LP' + String(seq % 1000000).padStart(6, '0')).toString('hex').toUpperCase();
  const iad = aid.startsWith('A000000004') ? '0110A00003220000000000000000000000FF' : '06010A03A00000';
  const tags = {
    '9F26': arqc, '9F27': '80', '9F10': iad, '9F37': unpred, '9F36': atc,
    '95': tvr, '9A': yy + mm + dd, '9C': '00', '9F02': amount, '5F2A': currency,
    '82': aip, '9F1A': country, '9F03': '000000000000', '9F33': 'E0F8C8',
    '9F34': cvm, '9F35': '22', '9F1E': ifd, '84': aid, '9F09': '0002',
    '9F41': tsc, '5F34': '01',
    ...(opts.extraTags || {}),
  };
  return Object.entries(tags).map(([k, v]) => tlv(k, v)).join('');
}

function toKeyBuf(key, expectedLen) {
  const s = String(key || '');
  let buf = /^[0-9a-fA-F]+$/.test(s) && s.length === expectedLen * 2
    ? Buffer.from(s, 'hex')
    : Buffer.from(s, 'utf8');
  if (buf.length < expectedLen) {
    const padded = Buffer.alloc(expectedLen);
    buf.copy(padded);
    return padded;
  }
  return buf.subarray(0, expectedLen);
}

const lpostHelpers = {
  tlv,
  emv,
  randomHex: (bytes = 8) => crypto.randomBytes(Math.max(1, Math.min(256, Number(bytes) || 8))).toString('hex').toUpperCase(),
  randomDigits: (len = 12) => {
    const n = Math.max(1, Math.min(128, Number(len) || 12));
    let out = '';
    while (out.length < n) out += String(crypto.randomInt(0, 10));
    return out;
  },
  uuid: () => crypto.randomUUID(),
  timestamp: () => Math.floor(Date.now() / 1000),
  timestampMs: () => Date.now(),
  base64Encode: (v) => Buffer.from(String(v ?? ''), 'utf8').toString('base64'),
  base64Decode: (v) => Buffer.from(String(v ?? ''), 'base64').toString('utf8'),
  hexEncode: (v) => Buffer.from(String(v ?? ''), 'utf8').toString('hex').toUpperCase(),
  hexDecode: (v) => Buffer.from(String(v ?? ''), 'hex').toString('utf8'),
  sha256: (v) => crypto.createHash('sha256').update(String(v ?? '')).digest('hex'),
  sha512: (v) => crypto.createHash('sha512').update(String(v ?? '')).digest('hex'),
  md5: (v) => crypto.createHash('md5').update(String(v ?? '')).digest('hex'),
  hmacSha256: (key, data) => crypto.createHmac('sha256', String(key ?? '')).update(String(data ?? '')).digest('hex'),
  aesEncrypt: (plaintext, key, iv = '', algo = 'aes-256-cbc', outEnc = 'base64') => {
    const keyLen = algo.includes('128') ? 16 : algo.includes('192') ? 24 : 32;
    const keyBuf = toKeyBuf(key, keyLen);
    const ivBuf = algo.includes('ecb') ? null : toKeyBuf(iv, 16);
    const cipher = crypto.createCipheriv(algo, keyBuf, ivBuf);
    let enc = cipher.update(String(plaintext ?? ''), 'utf8', outEnc);
    enc += cipher.final(outEnc);
    return enc;
  },
  aesDecrypt: (ciphertext, key, iv = '', algo = 'aes-256-cbc', inEnc = 'base64') => {
    const keyLen = algo.includes('128') ? 16 : algo.includes('192') ? 24 : 32;
    const keyBuf = toKeyBuf(key, keyLen);
    const ivBuf = algo.includes('ecb') ? null : toKeyBuf(iv, 16);
    const decipher = crypto.createDecipheriv(algo, keyBuf, ivBuf);
    let dec = decipher.update(String(ciphertext ?? ''), inEnc, 'utf8');
    dec += decipher.final('utf8');
    return dec;
  },
  des3Encrypt: (hexOrUtf8, keyHex, ivHex = '', mode = 'des-ede3-cbc') => {
    const keyBuf = toKeyBuf(keyHex, 24);
    const ivBuf = mode.includes('ecb') ? null : toKeyBuf(ivHex, 8);
    const cipher = crypto.createCipheriv(mode, keyBuf, ivBuf);
    const raw = String(hexOrUtf8 ?? '');
    const inBuf = /^[0-9a-fA-F]+$/.test(raw) && raw.length % 2 === 0 ? Buffer.from(raw, 'hex') : Buffer.from(raw, 'utf8');
    return Buffer.concat([cipher.update(inBuf), cipher.final()]).toString('hex').toUpperCase();
  },
};

const rl = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
rl.on('line', (line) => {
  if (!line.trim()) return;
  try {
    const req = JSON.parse(line);
    const code = String(req.script || '').trim();
    if (!code) {
      process.stdout.write(JSON.stringify({ ok: true, value: '' }) + '\n');
      return;
    }
    const sandbox = {
      lpost: lpostHelpers,
      ctx: req.ctx || {},
      Math, Date, JSON, String, Number, Boolean, Array, Object, RegExp, parseInt, parseFloat, encodeURIComponent, decodeURIComponent,
    };
    const wrapped = '(function(lpost, ctx) {\n' + code + '\n})(lpost, ctx)';
    let result;
    try {
      result = vm.runInNewContext(wrapped, sandbox, { timeout: 2000 });
    } catch (fnErr) {
      result = vm.runInNewContext(code, sandbox, { timeout: 2000 });
    }
    const out = result === undefined || result === null
      ? ''
      : (typeof result === 'object' ? JSON.stringify(result) : String(result));
    process.stdout.write(JSON.stringify({ ok: true, value: out }) + '\n');
  } catch (err) {
    process.stdout.write(JSON.stringify({ ok: false, error: err && err.message ? err.message : String(err) }) + '\n');
  }
});
`

type jsVMWorker struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	reader *bufio.Reader
}

var sharedJSWorker = &jsVMWorker{}

func (w *jsVMWorker) ensureStartedLocked() error {
	if w.cmd != nil && w.cmd.Process != nil && w.stdin != nil && w.reader != nil {
		return nil
	}
	nodePath, err := exec.LookPath("node")
	if err != nil {
		return errors.New("Node.js runtime (node) is required to run programmable JavaScript pool generators")
	}
	cmd := exec.Command(nodePath, "-e", jsWorkerScript)
	hideWorkerConsoleWindow(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("open js worker stdin: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("open js worker stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start js worker: %w", err)
	}
	w.cmd = cmd
	w.stdin = stdin
	w.reader = bufio.NewReaderSize(stdout, 256*1024)
	return nil
}

func (w *jsVMWorker) resetLocked() {
	if w.stdin != nil {
		_ = w.stdin.Close()
	}
	if w.cmd != nil && w.cmd.Process != nil {
		_ = w.cmd.Process.Kill()
		_, _ = w.cmd.Process.Wait()
	}
	w.cmd = nil
	w.stdin = nil
	w.reader = nil
}

// EvaluateJSGeneratorScript executes a user-authored JavaScript pool generator script inside a persistent sandboxed Node.js VM.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func EvaluateJSGeneratorScript(script string, ctxMap map[string]any) (string, error) {
	trimmed := strings.TrimSpace(script)
	if trimmed == "" {
		return "", nil
	}
	sharedJSWorker.mu.Lock()
	defer sharedJSWorker.mu.Unlock()

	for attempt := 0; attempt < 2; attempt++ {
		if err := sharedJSWorker.ensureStartedLocked(); err != nil {
			return "", err
		}
		payload, err := json.Marshal(map[string]any{
			"script": trimmed,
			"ctx":    ctxMap,
		})
		if err != nil {
			return "", err
		}
		if _, err := sharedJSWorker.stdin.Write(append(payload, '\n')); err != nil {
			sharedJSWorker.resetLocked()
			continue
		}
		line, err := sharedJSWorker.reader.ReadBytes('\n')
		if err != nil {
			sharedJSWorker.resetLocked()
			continue
		}
		var resp struct {
			OK    bool   `json:"ok"`
			Value string `json:"value"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(line, &resp); err != nil {
			return "", fmt.Errorf("decode js worker response: %w", err)
		}
		if !resp.OK {
			return "", fmt.Errorf("js generator error: %s", resp.Error)
		}
		return resp.Value, nil
	}
	return "", errors.New("js generator worker failed after restart")
}
