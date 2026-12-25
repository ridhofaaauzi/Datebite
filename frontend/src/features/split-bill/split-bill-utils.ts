export type SplitOwner = "me" | "partner" | "shared";

export interface SplitBillItem {
  id: number;
  name: string;
  price: number;
  owner: SplitOwner;
}

export interface SplitBillTotals {
  myTotal: number;
  partnerTotal: number;
  grandTotal: number;
}

export function calculateSplitBill(params: {
  mode: "equal" | "itemized";
  equalTotal: number;
  items: SplitBillItem[];
  taxPercent: number;
  servicePercent: number;
}): SplitBillTotals {
  const taxRate = Math.max(0, params.taxPercent || 0) / 100;
  const serviceRate = Math.max(0, params.servicePercent || 0) / 100;
  const multiplier = 1 + taxRate + serviceRate;

  let myTotal = 0;
  let partnerTotal = 0;

  if (params.mode === "equal") {
    const base = Math.max(0, params.equalTotal || 0);
    const grand = base * multiplier;
    myTotal = Math.round(grand / 2);
    partnerTotal = Math.round(grand - myTotal);
  } else {
    let mySub = 0;
    let partnerSub = 0;
    for (const item of params.items) {
      if (item.owner === "me") mySub += item.price;
      else if (item.owner === "partner") partnerSub += item.price;
      else {
        mySub += item.price / 2;
        partnerSub += item.price / 2;
      }
    }
    myTotal = Math.round(mySub * multiplier);
    partnerTotal = Math.round(partnerSub * multiplier);
  }

  return {
    myTotal,
    partnerTotal,
    grandTotal: myTotal + partnerTotal,
  };
}
