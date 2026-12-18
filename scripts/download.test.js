const {test} = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');
const fs = require('node:fs');

async function page(items) {
 const nodes = {};
 const document = {documentElement:{}, getElementById(id) {
  return nodes[id] ??= {options:[{},{}],selectedOptions:[{}],classList:{toggle(){}},
   setAttribute(){},removeAttribute(){},addEventListener(){}};
 }};
 const context = vm.createContext({document,navigator:{language:'uk',userAgent:'Windows ARM64'},
  fetch:async()=>({ok:!!items,json:async()=>items})});
 vm.runInContext(fs.readFileSync('docs/download/app.js','utf8'),context);
 await new Promise(resolve=>setImmediate(resolve));
 return nodes;
}
const assets = ['SHA256SUMS.txt'];
for(const arch of ['arm64','amd64']) {
 for(const suffix of ['windows-'+arch+'-setup.exe','windows-'+arch+'-portable.zip',
  'linux-'+arch+'.deb','linux-'+arch+'-portable.tar.gz','darwin-'+arch+'-installer.pkg',
  'darwin-'+arch+'-portable.zip']) assets.push('mcp-connect-'+suffix);
}
const release = {tag_name:'v0.4.15',published_at:'2026-12-18',author:{login:'SeredaLabs'},
 prerelease:true, assets:assets.map(name=>({name,state:'uploaded',size:10}))};
test('skip drafts, incomplete releases and other authors, sort versions numerically',async()=>{
 const nodes=await page([{...release,tag_name:'v0.4.16',draft:true},
  {...release,tag_name:'v0.4.17',assets:release.assets.slice(1)},
  {...release,tag_name:'v0.4.18',author:{login:'other'}},
  {...release,tag_name:'v0.4.9'},release]);
 assert.equal(nodes.version.textContent,'0.4.15 · Preview');
 assert.equal(nodes.installer.href,'https://github.com/SeredaLabs/mcp-connect/releases/download/v0.4.15/mcp-connect-windows-arm64-setup.exe');
});
test('API failure links to the public release list',async()=>{
 const nodes=await page(null);
 assert.equal(nodes.installer.href,'https://github.com/SeredaLabs/mcp-connect/releases');
 assert.equal(nodes.portable.hidden,true);
});
