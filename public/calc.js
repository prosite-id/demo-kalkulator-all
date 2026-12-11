(function (root) {
  var MAX_DIGITS = 15;
  var symbols = { "/": "÷", "*": "×", "-": "−", "+": "+" };

  function compute(a, b, op) {
    if (op === "+") return a + b;
    if (op === "-") return a - b;
    if (op === "*") return a * b;
    if (op === "/") return b === 0 ? NaN : a / b;
    return b;
  }

  function format(n) {
    if (!isFinite(n)) return "Error";
    return String(parseFloat(n.toPrecision(12)));
  }

  function createCalc() {
    var current = "0", previous = null, operator = null;
    var waiting = false, justEvaluated = false;

    function reset() {
      current = "0"; previous = null; operator = null;
      waiting = false; justEvaluated = false;
    }
    function fail() { reset(); current = "Error"; }

    return {
      num: function (d) {
        if (current === "Error" || justEvaluated) { current = "0"; justEvaluated = false; }
        waiting = false;
        if (d === ".") {
          if (current.indexOf(".") === -1) current += ".";
        } else if (current.replace(/[^0-9]/g, "").length < MAX_DIGITS) {
          current = current === "0" ? d : current + d;
        }
      },
      op: function (o) {
        if (current === "Error") return;
        if (operator && waiting) { operator = o; return; }
        if (operator) {
          previous = compute(previous, parseFloat(current), operator);
          if (!isFinite(previous)) { fail(); return; }
        } else {
          previous = parseFloat(current);
        }
        operator = o; current = "0"; waiting = true; justEvaluated = false;
      },
      equals: function () {
        if (!operator || waiting || current === "Error") return;
        var result = compute(previous, parseFloat(current), operator);
        operator = null; previous = null; waiting = false;
        if (!isFinite(result)) { fail(); return; }
        current = format(result); justEvaluated = true;
      },
      clear: reset,
      back: function () {
        if (current === "Error" || justEvaluated) { reset(); return; }
        current = current.slice(0, -1);
        if (current === "" || current === "-" || current === "-0") current = "0";
      },
      display: function () { return current.replace(".", ","); },
      expr: function () {
        return operator ? format(previous).replace(".", ",") + " " + symbols[operator] : "";
      }
    };
  }

  if (typeof module !== "undefined" && module.exports) module.exports = { createCalc: createCalc };
  else root.createCalc = createCalc;
})(this);
