// Hardcoded accounts + device ownership for testing (two devices, two accounts).
// Server-only: this file holds passwords, never import it into a client component.

export const ACCOUNTS = {
  ANUP:  { password: "anup123",  label: "Anup" },
  ayush: { password: "ayush123", label: "Ayush" },
};

// Which account a given agent device belongs to. On each Windows machine set the
// agent config `device_id` to one of these keys (e.g. device_id: "anup-pc"), so
// everything that device uploads is tagged to the right account.
export const DEVICE_ACCOUNTS = {
  "anup-pc":  "ANUP",
  "ayush-pc": "ayush",
};

export function accountForDevice(deviceId) {
  return DEVICE_ACCOUNTS[deviceId] || null;
}

// The device id an account installs onto (reverse of DEVICE_ACCOUNTS).
export function deviceForAccount(account) {
  return Object.keys(DEVICE_ACCOUNTS).find((d) => DEVICE_ACCOUNTS[d] === account) || null;
}
