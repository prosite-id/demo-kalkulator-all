(function (root) {
  var NUMBER = /^(\d+\.?\d*|\.\d+)(e[+-]?\d+)?/i;

  // Parser aritmetika: + - * / dan % sebagai persen (postfix, 50% = 0.5).
  // Mengembalikan null bila ekspresi tidak valid atau hasilnya bukan bilangan hingga.
  function evaluate(expr) {
    var pos = 0;
    var bad = {};

    function peek() { return expr.charAt(pos); }

    function postfix() {
      var m = NUMBER.exec(expr.slice(pos));
      if (!m) throw bad;
      pos += m[0].length;
      var v = parseFloat(m[0]);
      while (peek() === "%") { pos++; v /= 100; }
      return v;
    }

    function unary() {
      if (peek() === "-") { pos++; return -unary(); }
      return postfix();
    }

    function term() {
      var v = unary();
      while (peek() === "*" || peek() === "/") {
        var op = expr.charAt(pos++);
        var r = unary();
        v = op === "*" ? v * r : v / r;
      }
      return v;
    }

    function sum() {
      var v = term();
      while (peek() === "+" || peek() === "-") {
        var op = expr.charAt(pos++);
        var r = term();
        v = op === "+" ? v + r : v - r;
      }
      return v;
    }

    try {
      var result = sum();
      if (pos !== expr.length || !isFinite(result)) return null;
      return result;
    } catch (e) {
      if (e === bad) return null;
      throw e;
    }
  }

  function format(n) {
    return String(+n.toPrecision(12));
  }

  function initial() { return { expr: "", fresh: false, error: false }; }

  function lastNumber(expr) {
    var m = /(\d*\.?\d*)$/.exec(expr);
    return m ? m[1] : "";
  }

  // Menerapkan satu penekanan tombol; mengembalikan state baru.
  function press(state, key) {
    if (key === "clear") return initial();
    if (state.error) state = initial();
    var expr = state.expr;
    var isDigit = /^[0-9]$/.test(key);

    if (key === "back") return { expr: expr.slice(0, -1), fresh: false, error: false };

    if (key === "equals") {
      if (expr === "") return state;
      var r = evaluate(expr);
      if (r === null) return { expr: "", fresh: false, error: true };
      return { expr: format(r), fresh: true, error: false };
    }

    if (isDigit || key === ".") {
      if (state.fresh) expr = "";
      var num = lastNumber(expr);
      if (key === ".") {
        if (num.indexOf(".") !== -1) return { expr: expr, fresh: false, error: false };
        if (num === "") key = "0.";
        if (expr.slice(-1) === "%") return state;
      } else if (num === "0") {
        expr = expr.slice(0, -1); // normalkan nol di depan: 05 -> 5
      } else if (expr.slice(-1) === "%") {
        return state;
      }
      return { expr: expr + key, fresh: false, error: false };
    }

    // operator: + - * / %
    if (expr === "") return state;
    if (key === "%") {
      if (/[\d.]$/.test(expr) || expr.slice(-1) === "%") return { expr: expr + key, fresh: false, error: false };
      return state;
    }
    if (/[+\-*/]$/.test(expr)) expr = expr.slice(0, -1);
    return { expr: expr + key, fresh: false, error: false };
  }

  function display(state) {
    if (state.error) return "Error";
    return state.expr === "" ? "0" : state.expr.replace(/\*/g, "×").replace(/\//g, "÷");
  }

  var api = { evaluate: evaluate, press: press, initial: initial, display: display };
  if (typeof module !== "undefined" && module.exports) module.exports = api;
  else root.Calc = api;
})(this);
