export function formatVnd(amount: number) {
  return amount.toLocaleString("en-US") + " ₫";
}

// The API reports charges minus recorded payments. Show the direction in words.
export function tuitionBalance(balance: number) {
  const amount = formatVnd(Math.abs(balance));
  if (balance > 0) return { label: "Amount due", amount, color: "text-rose-800" };
  if (balance < 0) return { label: "Credit", amount, color: "text-blue-800" };
  return { label: "Nothing due", amount, color: "text-emerald-800" };
}
