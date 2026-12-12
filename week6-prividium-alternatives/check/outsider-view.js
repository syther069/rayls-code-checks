// What can an outsider read from three Enygma Public testnet transactions?
// Run: node outsider-view.js   (Node 18+, uses the public Rayls testnet RPC)
const RPC = 'https://testnet-rpc.rayls.com/';
const TX = {
  shield:  '0x2cb5200b72783ff1e834c1fa3af5658c32258c9f7ade8451f059f7b10915fe38',
  payment: '0x2e50bdefbb77d61746ca0afcaa2060d1455f69388db107003c32c3fca4744822',
  unshield:'0x701ad20ce60f4c56140fe8c9046c3496f2a19b832a5727c0b371e10b70518b36',
};
const USDR = '0x0000000000000000000000000000000000000400';
const RLS  = '0x07e17e17e17e17e17e17e17e17e17e17e17e17ea';
const TRANSFER = '0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef';
const call = async (method, params) => (await (await fetch(RPC, {method:'POST', headers:{'content-type':'application/json'},
  body: JSON.stringify({jsonrpc:'2.0', id:1, method, params})})).json()).result;
const addr = t => '0x' + t.slice(26);
const amt = d => Number(BigInt(d)) / 1e18;
(async () => {
  const out = {};
  for (const [name, hash] of Object.entries(TX)) {
    const tx = await call('eth_getTransactionByHash', [hash]);
    const rc = await call('eth_getTransactionReceipt', [hash]);
    const transfers = rc.logs.filter(l => l.topics[0] === TRANSFER && l.topics.length === 3)
      .map(l => ({token: l.address === USDR ? 'USDr' : l.address === RLS ? 'RLS' : l.address,
                  from: addr(l.topics[1]), to: addr(l.topics[2]), amount: amt(l.data)}));
    out[name] = {hash, block: parseInt(tx.blockNumber, 16), sentBy: tx.from, to: tx.to,
      gasUsed: parseInt(rc.gasUsed, 16), usdrTransfers: transfers.filter(t => t.token === 'USDr'),
      rlsTransfers: transfers.filter(t => t.token === 'RLS'), logCount: rc.logs.length};
  }
  console.log(JSON.stringify(out, null, 2));
})();
