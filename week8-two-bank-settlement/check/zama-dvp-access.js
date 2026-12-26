// Who was allowed to decrypt what in Zama's two published test DvP trades?
// Read-only. Ethereum Sepolia, public RPC. Node 18+: node zama-dvp-access.js
// The two trades are linked from
// https://www.zama.org/post/cmtat-confidential-launches-on-the-zama-protocol
const RPC = 'https://ethereum-sepolia-rpc.publicnode.com';
const call = async (method, params) => {
  const r = await fetch(RPC, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ jsonrpc: '2.0', id: 1, method, params }) });
  const j = await r.json();
  if (j.error) throw Error(method + ': ' + j.error.message);
  return j.result;
};
const BUYER = '0xabb60315753de82d30248e06a411abe1e5c33a3a';
const SELLER = '0x9eda849f4bd904d6e2125ea128726649f13adf02';
const CASH = '0xfce5c7069c5525ef6c8c2b2e35a745ba20a2f7cc'; // ctGBPMock, 6 decimals
const TX = {
  wrap: '0x60ac6212c2076b3491f8a660a430a7a2632d8995e649c3608093b2bbc0bfdb6d',
  modeA: '0x56c1c9a37f126a8784b2e009e9795ea9b0a47f41fa4f1ae56466919c1805448b',
  modeB: '0x982b20321746e20b552bbbf509956e7782377d8864c9255cdcecbe63c20cae2d',
};
const TRANSFER = '0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef'; // Transfer(address,address,uint256)
const CONF = '0x67500e8d0ed826d2194f514dd0d8124f35648ab6e3fb5e6ed867134cffe661e9'; // ConfidentialTransfer(address,address,bytes32)
const ALLOWED = '0xe2e1decee6e05ee246cd7c7f1337d25cdfd41dcbdcf8c57b61630be56cc7366a'; // Zama access list: Allowed(caller, account, handle)
const addr = t => '0x' + t.slice(26);
const who = a => (a === BUYER ? 'buyer' : a === SELLER ? 'seller' : a);
const pad = a => '0x' + a.slice(2).padStart(64, '0');

(async () => {
  const out = { network: 'Ethereum Sepolia, chain ID ' + parseInt(await call('eth_chainId', [])), run_utc: new Date().toISOString() };
  for (const [name, tx] of Object.entries(TX)) {
    const r = await call('eth_getTransactionReceipt', [tx]);
    const b = await call('eth_getBlockByNumber', [r.blockNumber, false]);
    const conf = r.logs.filter(l => l.topics[0] === CONF);
    const moved = new Set(conf.map(l => l.topics[3]));
    out[name] = {
      tx, block: parseInt(r.blockNumber), time: new Date(parseInt(b.timestamp) * 1000).toISOString(), success: r.status === '0x1',
      public_amounts: r.logs.filter(l => l.topics[0] === TRANSFER).map(l => ({ token: l.address, from: who(addr(l.topics[1])), to: who(addr(l.topics[2])), raw: BigInt(l.data).toString() })),
      encrypted_transfers: conf.map(l => ({ token: l.address, from: who(addr(l.topics[1])), to: who(addr(l.topics[2])), handle: l.topics[3] })),
      // Grants to the token contract itself are left out.
      decrypt_access: r.logs.filter(l => l.topics[0] === ALLOWED && addr(l.topics[2]) !== addr(l.topics[1]))
        .map(l => ({ token: addr(l.topics[1]), given_to: who(addr(l.topics[2])), handle: l.data.slice(0, 66), what: moved.has(l.data.slice(0, 66)) ? 'amount moved' : 'a balance' })),
    };
  }
  const w = await call('eth_getTransactionByHash', [TX.wrap]);
  out.wrap.requested_raw = BigInt('0x' + w.input.slice(74)).toString(); // 18 decimals
  out.wrap.rate = BigInt(await call('eth_call', [{ to: CASH, data: '0x2c4e722e' }, 'latest'])).toString();
  out.buyer_cash_inflows = [];
  for (let b = out.modeB.block; b > 10700000; b -= 45000) {
    const l = await call('eth_getLogs', [{ address: CASH, topics: [CONF, null, pad(BUYER)], fromBlock: '0x' + (b - 44999).toString(16), toBlock: '0x' + b.toString(16) }]);
    out.buyer_cash_inflows.push(...l.map(x => x.transactionHash));
  }
  const bal = (t, a) => call('eth_call', [{ to: t, data: '0x344ff101' + pad(a).slice(2) }, 'latest']); // confidentialBalanceOf(address)
  const ASSET = out.modeB.encrypted_transfers.find(x => x.token !== CASH).token;
  out.latest_balance_handles = { cash_buyer: await bal(CASH, BUYER), cash_seller: await bal(CASH, SELLER), asset_buyer: await bal(ASSET, BUYER), asset_seller: await bal(ASSET, SELLER) };
  console.log(JSON.stringify(out, null, 2));
})();
