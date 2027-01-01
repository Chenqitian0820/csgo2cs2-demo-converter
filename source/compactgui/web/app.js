'use strict';
const $ = id => document.getElementById(id);
const fieldIds=['input','donor','output','map','inspect','verify','pick-input','pick-donor','pick-output','find-donor','start'];
let busy=false, pending=false, lastSource='', defaultOutput='', previousLog='', lastStatus='', pollBusy=false;
async function api(action, data={}) {
  const response=await fetch('api/'+action,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data),cache:'no-store'});
  const result=await response.json();
  if(!response.ok){const error=new Error(result.error||'操作失败');error.overwrite=!!result.overwrite;throw error}
  return result;
}
function status(text,kind='idle'){
  $('status').textContent=text;$('status').title=text;
  $('dot').className='status-dot '+kind;
}
function controls(){
  for(const id of fieldIds) $(id).disabled=busy||pending;
  $('progress').classList.toggle('hidden',!busy);
  $('cancel').classList.toggle('hidden',!busy||lastStatus==='finding');
  $('cancel').disabled=lastStatus==='cancelling';
  $('copy').disabled=!previousLog;
}
function settingsSummary(){
  const map=$('map').value.trim()||'自动地图';
  const modes={off:'原始检视',knife:'补全刀具',all:'补全检视',none:'关闭检视'};
  $('settings-summary').textContent=map+' · '+modes[$('inspect').value]+($('verify').checked?' · 校验':'');
}
async function operation(fn){
  if(busy||pending)return;
  pending=true;controls();
  try{await fn()}catch(e){status(e.message,'error')}
  finally{pending=false;controls()}
}
async function selectSource(path){
  if(!path||path===lastSource)return;
  const result=await api('source',{path});
  const oldDefault=defaultOutput;
  lastSource=result.path;defaultOutput=result.output;
  $('input').value=result.path;$('map').value=result.map;
  if(!$('output').value.trim()||$('output').value===oldDefault) $('output').value=defaultOutput;
  settingsSummary();status('已识别地图 · '+result.map,'success');
}
for(const kind of ['input','donor','output']){
  $('pick-'+kind).addEventListener('click',()=>operation(async()=>{
    const result=await api('pick',{kind,path:$(kind).value});
    if(result.path){
      if(kind==='input') await selectSource(result.path);
      else $(kind).value=result.path;
    }
  }));
}
$('input').addEventListener('change',()=>operation(()=>selectSource($('input').value.trim())));
for(const id of ['map','inspect','verify']) $(id).addEventListener('change',settingsSummary);
$('find-donor').addEventListener('click',()=>operation(async()=>{
  if($('input').value.trim()&&$('input').value.trim()!==lastSource) await selectSource($('input').value.trim());
  const result=await api('find',{input:$('input').value.trim()});
  applyState(result);
}));
$('start').addEventListener('click',()=>operation(async()=>{
  if($('input').value.trim()!==lastSource) await selectSource($('input').value.trim());
  const data={input:$('input').value.trim(),donor:$('donor').value.trim(),output:$('output').value.trim(),map:$('map').value.trim(),inspect:$('inspect').value,verify:$('verify').checked,force:false};
  try{applyState(await api('convert',data));}
  catch(e){if(!e.overwrite)throw e;if(confirm('输出文件已存在。是否覆盖？')){data.force=true;applyState(await api('convert',data));}}
}));
$('cancel').addEventListener('click',async()=>{try{applyState(await api('cancel'))}catch(e){status(e.message,'error')}});
$('folder').addEventListener('click',async()=>{try{await api('folder',{path:$('output').value.trim()})}catch(e){status(e.message,'error')}});
$('help').addEventListener('click',async e=>{e.preventDefault();try{await api('help')}catch(e){status(e.message,'error')}});
$('copy').addEventListener('click',async()=>{try{
  await navigator.clipboard.writeText(previousLog);
  const label=$('copy');label.textContent='已复制';setTimeout(()=>label.textContent='复制日志',1200);
}catch(e){$('log').focus();status('请选中日志后复制','error')}});
function applyState(s){
  if(!s||!s.phase)return;
  busy=s.busy;
  if(s.phase!==lastStatus||s.message!==lastMessage){
    if(s.phase!=='idle')status(s.message,s.busy?'running':s.phase==='success'?'success':s.phase==='error'?'error':'idle');
    if(s.phase==='error')$('log-details').open=true;
    if(s.phase==='success'&&lastStatus==='finding'&&s.donor)$('donor').value=s.donor;
    // A completed search may arrive after the start response, even for a tiny demo.
    if(s.donor&&s.job==='find'&&!s.busy)$('donor').value=s.donor;
    lastStatus=s.phase;lastMessage=s.message;
  }
  if(s.log!==previousLog){
    previousLog=s.log||'';
    $('log').textContent=previousLog;
    $('log').scrollTop=$('log').scrollHeight;
  }
  $('log-hint').textContent=s.log?(s.busy?'实时更新':s.phase==='error'?'查看错误':'查看详情'):'暂无记录';
  controls();
}
let lastMessage='';
async function poll(){
  if(pollBusy)return;pollBusy=true;
  try{const response=await fetch('api/status',{cache:'no-store'});if(response.ok)applyState(await response.json())}
  catch(e){if(busy)status('本地程序连接中断，请重新打开','error')}
  finally{pollBusy=false}
}
window.addEventListener('beforeunload',e=>{if(busy){e.preventDefault();e.returnValue='';}});
settingsSummary();controls();poll();setInterval(poll,650);
