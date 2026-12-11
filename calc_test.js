const assert = require("node:assert");
const Calc = require("./public/calc.js");

function type(keys) {
  return keys.reduce((s, k) => Calc.press(s, k), Calc.initial());
}
const seq = (str) => str.split("");

// evaluate
assert.strictEqual(Calc.evaluate("2+3*4"), 14);
assert.strictEqual(Calc.evaluate("10/4"), 2.5);
assert.strictEqual(Calc.evaluate("50%"), 0.5);
assert.strictEqual(Calc.evaluate("-3+5"), 2);
assert.strictEqual(Calc.evaluate("1/0"), null);
assert.strictEqual(Calc.evaluate("2+"), null);
assert.strictEqual(Calc.evaluate("alert(1)"), null);

// nol di depan
assert.strictEqual(type(seq("05")).expr, "5");
assert.strictEqual(type(seq("100+05")).expr, "100+5");
assert.strictEqual(type([...seq("100+05"), "equals"]).expr, "105");
let s = type([...seq("3-3"), "equals", "7"]);
assert.strictEqual(s.expr, "7"); // digit setelah hasil memulai ekspresi baru
assert.strictEqual(type(seq("0.5")).expr, "0.5");
assert.strictEqual(type(seq("1..2")).expr, "1.2");
assert.strictEqual(type(seq("5+.")).expr, "5+0.");

// operator & persen
assert.strictEqual(type(seq("5+*3")).expr, "5*3");
assert.strictEqual(Calc.display(type(seq("5*3"))), "5×3");
assert.strictEqual(type([...seq("50%"), "equals"]).expr, "0.5");

// operator melanjutkan hasil
assert.strictEqual(type([...seq("2+3"), "equals", "*", "2", "equals"]).expr, "10");

// backspace, clear, error
assert.strictEqual(type([...seq("123"), "back"]).expr, "12");
assert.strictEqual(type([...seq("12"), "clear"]).expr, "");
s = type([...seq("1/0"), "equals"]);
assert.strictEqual(Calc.display(s), "Error");
assert.strictEqual(Calc.press(s, "4").expr, "4");

// hasil eksponen tetap bisa dilanjutkan
s = type([...seq("999999999999*999999999999*9999"), "equals"]);
assert.ok(/e\+/.test(s.expr), s.expr);
s = Calc.press(Calc.press(s, "+"), "1");
assert.notStrictEqual(Calc.press(s, "equals").error, true);

console.log("ok");
