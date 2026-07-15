import type {
  CalculateRequest,
  CalculateResponse,
} from "../types/calculator";

export async function calculate(
  request: CalculateRequest
): Promise<CalculateResponse> {
  const response = await fetch(
    "http://localhost:8080/api/v1/calculate",
    {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(request),
    }
  );

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error);
  }

  return response.json();
}







