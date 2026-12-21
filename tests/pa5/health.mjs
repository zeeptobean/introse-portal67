for (let sample=1;sample<=3;sample++) {
  for(let port=8080;port<=8086;port++) {
    const start=performance.now();
    const res=await fetch("http://127.0.0.1:"+port+"/health",{signal:AbortSignal.timeout(3000)});
    await res.arrayBuffer();
    const ms=performance.now()-start;
    console.log(sample,port,res.status,ms.toFixed(2));
    if(res.status!==200 || ms>50) process.exitCode=1;
  }
  if(sample<3) await new Promise(resolve=>setTimeout(resolve,10000));
}
