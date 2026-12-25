import { describe, expect, it } from "vitest";
import { calculateSplitBill } from "./split-bill-utils";

describe("calculateSplitBill", () => {
  it("splits equally with tax and service charge", () => {
    const res = calculateSplitBill({
      mode: "equal",
      equalTotal: 100000,
      items: [],
      taxPercent: 10,
      servicePercent: 5,
    });
    expect(res.grandTotal).toBe(115000);
    expect(res.myTotal).toBe(57500);
    expect(res.partnerTotal).toBe(57500);
  });

  it("splits itemized orders including shared items proportionally", () => {
    const res = calculateSplitBill({
      mode: "itemized",
      equalTotal: 0,
      items: [
        { id: 1, name: "Bakso", price: 30000, owner: "me" },
        { id: 2, name: "Ramen", price: 50000, owner: "partner" },
        { id: 3, name: "Dimsum", price: 40000, owner: "shared" },
      ],
      taxPercent: 10,
      servicePercent: 0,
    });
    // me = (30k + 20k) * 1.1 = 55k; partner = (50k + 20k) * 1.1 = 77k
    expect(res.myTotal).toBe(55000);
    expect(res.partnerTotal).toBe(77000);
    expect(res.grandTotal).toBe(132000);
  });
});
