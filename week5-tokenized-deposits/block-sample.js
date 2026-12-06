// Read-only check of the Rayls testnet. Paste into the browser console on
// https://testnet-explorer.rayls.com (the RPC accepts calls from that page).
// It reads the last 1,000 blocks and prints a summary. It sends no transactions.
const post = async (body) => (await fetch('https://testnet-rpc.rayls.com/', {method:'POST', headers:{'content-type':'application/json'}, body: JSON.stringify(body)})).json();
const chainId = (await post({jsonrpc:'2.0',method:'eth_chainId',params:[],id:1})).result;
const head = parseInt((await post({jsonrpc:'2.0',method:'eth_blockNumber',params:[],id:1})).result,16);
const N = 1000; const out = [];
for (let s = head-N+1; s <= head; s += 100) {
  const batch = []; for (let n = s; n < Math.min(s+100, head+1); n++) batch.push({jsonrpc:'2.0', method:'eth_getBlockByNumber', params:['0x'+n.toString(16), false], id:n});
  for (const r of await post(batch)) { const b = r.result; out.push({n: parseInt(b.number,16), ts: parseInt(b.timestamp,16), txs: b.transactions.length, baseFee: parseInt(b.baseFeePerGas||'0x0',16)}); }
}
out.sort((a,b)=>a.n-b.n);
const gaps = out.slice(1).map((b,i)=>b.ts-out[i].ts);
({runAtUTC: new Date().toISOString(), chainId: parseInt(chainId,16), first: out[0].n, last: out.at(-1).n,
  spanSec: out.at(-1).ts-out[0].ts, avgBlockSec: (out.at(-1).ts-out[0].ts)/(out.length-1), maxGapSec: Math.max(...gaps),
  gaps1s: gaps.filter(g=>g===1).length, gaps0s: gaps.filter(g=>g===0).length,
  txTotal: out.reduce((a,b)=>a+b.txs,0), baseFeesWei: [...new Set(out.map(b=>b.baseFee))]})
