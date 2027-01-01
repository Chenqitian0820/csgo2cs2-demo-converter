"""Build a dependency-free x64 Windows COFF resource object (icon + DPI manifest).
Re-run after changing bin/csgo2cs2.ico. Go links resource_windows_amd64.syso.
"""
from pathlib import Path
import struct

here=Path(__file__).resolve().parent
icon_bytes=(here.parents[1]/"bin"/"csgo2cs2.ico").read_bytes()
reserved,kind,count=struct.unpack_from("<HHH",icon_bytes)
assert (reserved,kind)==(0,1)
data={}
group=bytearray(icon_bytes[:6])
for i in range(count):
    w,h,colors,res,planes,bpp,length,off=struct.unpack_from("<BBBBHHII",icon_bytes,6+16*i)
    id=i+1
    data[(3,id,1033)]=icon_bytes[off:off+length]
    group+=struct.pack("<BBBBHHIH",w,h,colors,res,planes,bpp,length,id)
data[(14,1,1033)]=bytes(group)
data[(24,1,1033)]=b'''<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
 <assemblyIdentity version="0.1.18.0" processorArchitecture="amd64" name="DemoConverter" type="win32"/>
 <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo>
 <dependency><dependentAssembly><assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/></dependentAssembly></dependency>
 <application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings><dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true</dpiAware><dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness></windowsSettings></application>
</assembly>'''
tree={}
for (typ,id,lang),value in data.items():
    tree.setdefault(typ,{}).setdefault(id,{})[lang]=value
rsrc=bytearray();leaves=[]
def alloc(n):
    off=len(rsrc);rsrc.extend(b"\0"*n);return off
def directory(node):
    offset=alloc(16+8*len(node))
    struct.pack_into("<IIHHHH",rsrc,offset,0,0,0,0,0,len(node))
    for i,key in enumerate(sorted(node)):
        val=node[key]
        if isinstance(val,dict):
            ptr=directory(val)|0x80000000
        else:
            ptr=alloc(16)
            leaves.append((ptr,val))
        struct.pack_into("<II",rsrc,offset+16+8*i,key,ptr)
    return offset
directory(tree)
for entry,blob in leaves:
    rsrc.extend(b"\0"*((-len(rsrc))%4));offset=len(rsrc);rsrc.extend(blob)
    struct.pack_into("<IIII",rsrc,entry,offset,len(blob),0,0)
rsrc.extend(b"\0"*((-len(rsrc))%4))
# AMD64 IMAGE_REL_AMD64_ADDR32NB relocations resolve offsets relative to the PE image.
reloc=b"".join(struct.pack("<IIH",entry,0,3) for entry,_ in leaves)
raw_off=60;reloc_off=raw_off+len(rsrc);sym_off=reloc_off+len(reloc)
header=struct.pack("<HHIIIHH",0x8664,1,0,sym_off,1,0,0)
section=struct.pack("<8sIIIIIIHHI",b".rsrc\0\0\0",0,0,len(rsrc),raw_off,reloc_off,0,len(leaves),0,0x40000040)
symbol=struct.pack("<8sIhHBB",b".rsrc\0\0\0",0,1,0,3,0)
out=here/"resource_windows_amd64.syso"
out.write_bytes(header+section+rsrc+reloc+symbol+struct.pack("<I",4))
print(out, out.stat().st_size)
