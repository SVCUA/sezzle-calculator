import { useState } from "react";
import { calculate } from "../services/calculatorAPI";

function Calculator() {
  const [numberA, setNumberA] = useState("");
  const [numberB, setNumberB] = useState("");
  const [operation, setOperation] = useState("add");
  const [result, setResult] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleCalculate = async () => {

    setError("");
    setResult(null);
    
    if (!numberA) {
      setError("Number A is required");
      return;
    }

    if (operation !== "sqrt" && !numberB) {
      setError("Number B is required");
      return;
    }

    try {
      setLoading(true);

      const response = await calculate({
        operation,
        a: Number(numberA),
        b: Number(numberB),
      });

      setResult(response.result);

    } catch (err) {

      if (err instanceof Error) {
        setError(err.message);
      }

    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <h1>Calculator</h1>

      <div>
        <label>Number A</label>
        <input
          type="number"
          value={numberA}
          onChange={(e) => setNumberA(e.target.value)}
        />
      </div>

      <div>
        <label>Number B</label>
        <input
          type="number"
          value={numberB}
          disabled={operation === "sqrt"}
          onChange={(e) => setNumberB(e.target.value)}
        />
      </div>

      <div>
        <label>Operation</label>
        <select
          value={operation}
          onChange={(e) => setOperation(e.target.value)}
        >
          <option value="add">Add</option>
          <option value="subtract">Subtract</option>
          <option value="multiply">Multiply</option>
          <option value="divide">Divide</option>
          <option value="power">Power</option>
          <option value="sqrt">Square Root</option>
        </select>
      </div>

      <button onClick={handleCalculate} disabled={loading}>
        {loading ? "Calculating..." : "Calculate"}
      </button>

      {error && <p style={{ color: "red" }}>{error}</p>}
      {result !== null && <p>Result: {result}</p>}
    </div>
  );
}

export default Calculator;










