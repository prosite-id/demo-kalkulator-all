const assert = require("assert");
const { createCalc } = require(process.argv[2]);

function run(keys) {
  const c = createCalc();
  for (const k of keys) {
    if (/^[0-9.]$/.test(k)) c.num(k);
    else if ("+-*/".includes(k)) c.op(k);
    else if (k === "=") c.equals();
    else if (k === "C") c.clear();
    else if (k === "<") c.back();
  }
  return c;
}

assert.strictEqual(run("2+3=").display(), "5");
assert.strictEqual(run("5*+3=").display(), "8");
assert.strictEqual(run("5*=").display(), "0");
assert.strictEqual(run("5/+").display(), "0");
assert.strictEqual(run("5/+").expr(), "5 +");
assert.strictEqual(run("5/0=").display(), "Error");
assert.strictEqual(run("5/0+").display(), "Error");
assert.strictEqual(run("1.5+1=").display(), "2,5");
assert.strictEqual(run("2+3+4=").display(), "9");
assert.strictEqual(run("12<").display(), "1");
assert.strictEqual(run("1<").display(), "0");
assert.strictEqual(run("2-5=<").display(), "0");
assert.strictEqual(run("9".repeat(25)).display(), "9".repeat(15));
assert.strictEqual(run("9".repeat(25) + "*" + "9".repeat(10) + "=<7").display(), "7");
assert.strictEqual(run("2+3=+1=").display(), "6");
assert.strictEqual(run("2+3=4").display(), "4");
