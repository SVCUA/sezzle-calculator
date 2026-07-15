import {
  render,
  screen,
  fireEvent,
} from "@testing-library/react";
import { describe, test, expect } from "vitest";

import Calculator from "./Calculator";

describe("Calculator", () => {
  test("renders calculator title", () => {
    render(<Calculator />);

    expect(
      screen.getByText("Calculator")
    ).toBeInTheDocument();
  });

  test("shows validation error when Number A is empty", () => {
    render(<Calculator />);

    const button = screen.getByRole("button", {
      name: /calculate/i,
    });

    fireEvent.click(button);

    expect(
      screen.getByText("Number A is required")
    ).toBeInTheDocument();
  });
});







