const fs=require('fs'),vm=require('vm'),assert=require('assert');
const d=fs.readFileSync(process.argv[2],'utf8');
for(const m of d.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/gi))if(!/\bsrc\s*=/.test(m[1])&&(!/\btype\s*=/.test(m[1])||/javascript/.test(m[1])))new vm.Script(m[2]);
const code=d.slice(d.indexOf(' function editBook(raw)'),d.indexOf(' function books(){'));
const context={URL,BOOKS_KEY:'catalog',MARK_PREFIX:'mark:',PAGE_PREFIX:'total:',firstBook:{id:'DAHbOZ_XOJI',pages:394},canva:s=>s,localStorage:{getItem:k=>memory.get(k)??null,setItem:(k,v)=>memory.set(k,v)}};
const memory=new Map();vm.createContext(context);vm.runInContext(code,context);
const book=context.editBook({title:'New',url:'https://canva.com/design/TEST/KEY/edit?utm_source=x'});
assert.equal(book.url,'https://www.canva.com/design/TEST/KEY/edit');assert.equal(book.pages,0);assert(book.interactive);
for(const url of ['https://www.canva.com/design/TEST/KEY/view','https://www.canva.com/design/TEST/KEY/view?embed','https://canva.link/test','https://evil.example/design/TEST/KEY/edit','https://www.canva.com/design/TEST/KEY/edit?embed'])assert.equal(context.editBook({title:'x',url}),null,url);
const old={title:'Legacy',url:'https://www.canva.com/design/TEST/KEY/view?embed',pages:30};
assert(context.cleanBook(old).legacy);memory.set('catalog',JSON.stringify([old]));memory.set('mark:TEST',JSON.stringify({page:25}));
assert.equal(context.bookMark(book),25);assert.equal(context.bookPages(book),0);context.rememberBookPages(book,50);assert.equal(context.bookPages(book),50);context.rememberBookPages(book,20);assert.equal(context.bookPages(book),20);assert.equal(context.bookMark(book),null);assert.equal(JSON.parse(memory.get('mark:TEST')).page,25);
console.log('PASS JS syntax, edit-only registration, unknown total, legacy book and bookmark retention');

const pending=context.editBook({url:'https://www.canva.com/design/NEW/KEY/edit'});assert(pending.titlePending);assert.equal(pending.title,'제목 확인 전');memory.set('catalog',JSON.stringify([pending,book]));memory.set('mark:NEW',JSON.stringify({page:12}));assert(context.rememberBookTitle(pending,'새로운 책'));assert.equal(context.catalog().find(x=>x.id==='NEW').title,'새로운 책');assert.equal(context.bookMark(pending),12);assert(!context.rememberBookTitle(pending,'다른 제목'));assert(!context.rememberBookTitle(book,'교사 제목 덮어쓰기'));assert.equal(context.catalog().find(x=>x.id==='TEST').title,'New');console.log('PASS optional title, first confirmed title persistence, teacher title protection and bookmark retention');