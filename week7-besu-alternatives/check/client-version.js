// Ask public RPC endpoints which execution client they report (web3_clientVersion).
// Run: node client-version.js   (Node 18+)
const EP = {
  'Ethereum (publicnode)': 'https://ethereum-rpc.publicnode.com',
  'Linea': 'https://rpc.linea.build',
  'ZKsync Era': 'https://mainnet.era.zksync.io',
  'Rayls Mainnet': 'https://mainnet-rpc.rayls.com/',
  'Rayls Public Chain testnet': 'https://testnet-rpc.rayls.com/',
};
const call = async (url, method) => {
  const r = await fetch(url, {method: 'POST', headers: {'content-type': 'application/json'},
    body: JSON.stringify({jsonrpc: '2.0', id: 1, method, params: []})});
  return (await r.json()).result;
};
(async () => {
  const out = {checkedAt: new Date().toISOString()};
  for (const [name, url] of Object.entries(EP)) {
    out[name] = {url, chainId: parseInt(await call(url, 'eth_chainId'), 16), client: await call(url, 'web3_clientVersion')};
  }
  console.log(JSON.stringify(out, null, 2));
})();
