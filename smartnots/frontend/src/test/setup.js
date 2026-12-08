// ROL:     COMPOSITION
//          Her test dosyasından önce koşan kurulum.
// KALIP:   -

import { cleanup } from "@testing-library/react";
import { afterEach, vi } from "vitest";

afterEach(() => {
  // Çizilen bileşenler sökülüyor; yoksa bir testin DOM'u diğerine sızar.
  cleanup();
  vi.restoreAllMocks();
});
