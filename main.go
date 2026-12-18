package main

import (
	"archive/zip"
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const ui = `<!doctype html><html><head><meta charset="utf-8"><title>osu//bg v0.4.1</title>
<style>
*{box-sizing:border-box}
body{margin:0;color:#ece9e2;font-family:"Segoe UI",system-ui,sans-serif;padding:64px 24px 72px;
background:radial-gradient(900px 420px at 50% -120px,#c6ff0014,transparent 65%),#111014}
.page{max-width:1120px;margin:0 auto}
header{margin-bottom:8px}
h1{font-size:clamp(48px,7vw,76px);margin:0;font-weight:800;letter-spacing:-.04em;line-height:.95}
h1 .slash{color:#c6ff00}
.tag{color:#a49f96;margin:16px 0 0;font-size:17px;max-width:560px;line-height:1.65}
.layout{display:grid;grid-template-columns:260px 1fr 260px;gap:24px;margin-top:24px;align-items:start}
@media(max-width:1080px){.layout{grid-template-columns:1fr}}
.side{display:grid;gap:16px;position:sticky;top:24px}
@media(max-width:860px){.side{position:static}}
.box{background:#1a191f;border:1px solid #2b2933;border-radius:16px;padding:20px 22px}
.box h3{margin:0 0 12px;font-size:11px;text-transform:uppercase;letter-spacing:.14em;color:#c6ff00;font-family:Consolas,monospace}
.box p,.box li{color:#b8b3a9;font-size:14px;line-height:1.7}
.box ol,.box ul{margin:0;padding-left:18px}
.card{background:#1a191f;border:1px solid #2b2933;border-radius:16px;padding:28px;margin-bottom:20px;
box-shadow:0 24px 48px -32px #000}
.card h2{margin:0 0 20px;font-size:15px;text-transform:uppercase;letter-spacing:.12em;font-family:Consolas,monospace;color:#a49f96}
#drop{border:2px dashed #3d3a47;border-radius:14px;padding:44px 16px;text-align:center;cursor:pointer;
color:#c6ff00;font-size:17px;transition:border-color .2s,background .2s,transform .2s}
#drop:hover,#drop.over{border-color:#c6ff00;background:#c6ff000d;transform:translateY(-1px)}
#status{color:#9fd8e8;font-size:13px;margin-top:14px;min-height:18px;word-break:break-word}
.row{display:flex;gap:10px;flex-wrap:wrap;align-items:center;margin:16px 0}
button{background:#22212a;color:#ece9e2;border:1px solid #3d3a47;border-radius:999px;padding:10px 18px;
font-family:inherit;font-size:14px;cursor:pointer;transition:border-color .18s,color .18s,transform .18s}
button:hover{border-color:#8a8698;transform:translateY(-1px)}
button.on{border-color:#c6ff00;color:#c6ff00}
input[type=color]{width:52px;height:40px;background:none;border:1px solid #3d3a47;border-radius:10px;padding:2px}
input[type=text]{background:#111014;color:#ece9e2;border:1px solid #3d3a47;border-radius:10px;padding:10px;width:110px;font-family:inherit}
label{font-size:14px;color:#b8b3a9}
#go{width:100%;padding:18px;font-size:17px;font-weight:700;background:#c6ff00;color:#111014;border:none;
border-radius:14px;cursor:pointer;transition:transform .18s,box-shadow .18s}
#go:hover:not(:disabled){transform:translateY(-1px);box-shadow:0 16px 32px -16px #c6ff0088}
#go:disabled{background:#2b2933;color:#6e6a78;cursor:not-allowed}
canvas{width:100%;border-radius:14px;background:#000}
#anim{background:transparent;border-radius:0}
.note{font-size:13px;color:#8f8a80;line-height:1.7}
footer{margin-top:40px;border-top:1px solid #2b2933;padding-top:24px}
footer p{color:#8f8a80;font-size:13px;line-height:1.9;margin:0 0 16px;max-width:760px}
footer b{color:#b8b3a9}
::selection{background:#c6ff00;color:#111014}
</style></head><body><div class="page">
<header><h1>osu<span class="slash">//</span>bg <span style="font-size:14px;color:#8f8a80;font-weight:400">v0.4.1</span></h1>
<p class="tag">Swap a map background for white, charcoal, your colour or your picture. Made after finding out rrtyui used to do this by hand. Runs on your PC, nothing uploads anywhere.</p></header>
<canvas id="anim" width="1120" height="100"></canvas>
<div class="layout">
<aside class="side">
<div class="box"><h3>How it works</h3><ol>
<li>Download a map (.osz) from osu!</li>
<li>Drop it here, pick a background</li>
<li>Double-click the new file, play as usual</li>
<li>Set background dim to 0%</li></ol></div>
</aside>
<main>
<div class="card"><h2>1. Your maps</h2>
<div id="drop">Drop .osz maps here, or click to pick<br><span class="note">up to 727 at once. yes, 727</span></div>
<input type="file" id="file" accept=".osz" multiple hidden>
<div id="status"></div></div>
<div class="card"><h2>2. Pick a background</h2>
<div class="row"><button data-preset="white" class="on">White</button><button data-preset="charcoal">Charcoal</button><button data-preset="grey" style="position:relative;border:2px solid #ffb347;color:#ffb347">Grey · rrtyui<span style="position:absolute;top:-15px;right:-9px;font-size:17px;transform:rotate(18deg)">👑</span><span style="display:block;font-size:10px">recommended</span></button><button data-preset="black">Black</button></div>
<div class="row"><input type="color" id="color" value="#ffffff"><input type="text" id="hex" value="#FFFFFF">
<button id="imgBtn" type="button">Custom image</button><span id="imgName" class="note"></span>
<input type="file" id="imgFile" accept="image/png,image/jpeg,image/gif" hidden></div>
<p class="note">Custom image tip: use 1920×1080 (16:9). Other sizes get stretched to fit, no cropping.</p>
<div class="row"><label><input type="checkbox" id="border"> Draw play area square on the background</label>
<label>Your resolution</label><input type="text" id="resW" value="1920" style="width:70px"><span>×</span><input type="text" id="resH" value="1080" style="width:70px"></div>
<canvas id="prev" width="720" height="300"></canvas></div>
<button id="go" disabled>Generate</button>
</main><aside class="side"><div class="box"><h3>Scores and pp</h3>
<p>Only the background picture changes. Difficulty files stay identical, so the map checksum and score submission work normally.</p>
<p>Map already imported? Delete the old mapset in-game first, then import the new one.</p></div>
</aside></div>
<footer>
<p><b>Privacy.</b> This runs 100% locally on your computer. No data collection, no analytics, no accounts, no network requests. Your files never leave your machine.</p>
<p><b>Disclaimer.</b> Fan-made tool, not affiliated with osu! or ppy Pty Ltd. Provided as-is, without warranty. Use at your own risk and keep backups of your original maps. The authors are not responsible for lost files, rejected scores or account actions.</p>
<p><b>Rules note.</b> In theory this violates nothing: it only swaps the background image, like background dim or a skin. Difficulty files stay byte-identical, gameplay, timing and hit objects are untouched. This is not legal advice and osu! staff have the final say on their rules.</p>
</footer></div><script>
let files=[];let customImg=null;const $=id=>document.getElementById(id);
const presets={white:['#ffffff',100],charcoal:['#2b2b2b',100],grey:['#808080',100],black:['#000000',100]};
function sync(){ $('hex').value=$('color').value.toUpperCase(); draw(); }
let prevT=0;const prevTrail=[];
function draw(){ /* background redraw happens in the animation loop */ }
function drawPreview(){const c=$('prev').getContext('2d');prevT+=0.016;
 c.fillStyle='#000';c.fillRect(0,0,720,300);
 if(window._customPreview){c.drawImage(window._customPreview,0,0,720,300);}
 else{c.fillStyle=$('color').value;c.fillRect(0,0,720,300);}
 if($('border')&&$('border').checked){c.strokeStyle='rgba(128,128,128,0.9)';c.lineWidth=3;c.strokeRect(130,24,460,252);}
 const cols=!window._customPreview?['#1e3cc8','#c81e3c']:['#fff2dc','#d2dcff'];
 const cx=360,cy=150,R=95,star=[],step=0.95;
 for(let i=0;i<5;i++){const a=-Math.PI/2+i*2*Math.PI/5;star.push([cx+R*Math.cos(a),cy+R*Math.sin(a)]);}
 const cycle=star.length*step+0.8, tt=prevT%cycle;
 star.forEach((p,i)=>{const local=tt-i*step;
  if(local<-step||local>1.5)return;
  const ph=Math.max(0,Math.min(1,local/step));
  const fade=local>step?Math.max(0,1-(local-step)/0.5):1;
  c.beginPath();c.arc(p[0],p[1],20,0,7);c.strokeStyle=cols[i%2];c.lineWidth=5;c.globalAlpha=fade;c.stroke();
  if(local<=step){c.beginPath();c.arc(p[0],p[1],20+30*(1-ph),0,7);
   c.strokeStyle='#7aa800';c.lineWidth=2;c.globalAlpha=(0.25+0.75*ph)*fade;c.stroke();}
  c.globalAlpha=1;});
 const idx=Math.min(star.length-1,Math.floor(tt/step));
 const frac=Math.min(1,(tt-idx*step)/step);
 const a=star[Math.max(0,idx-1)],b=star[idx];
 const e=frac<0.5?2*frac*frac:1-Math.pow(-2*frac+2,2)/2;
 const px=a[0]+(b[0]-a[0])*e, py=a[1]+(b[1]-a[1])*e;
 prevTrail.push([px,py]);if(prevTrail.length>26)prevTrail.shift();
 prevTrail.forEach((p,i)=>{const k=i/prevTrail.length;
  c.beginPath();c.arc(p[0],p[1],2+5*k,0,7);
  c.fillStyle='#00b8d9';c.globalAlpha=k*0.55;c.fill();});
 c.globalAlpha=1;
 c.beginPath();c.arc(px,py,8,0,7);c.fillStyle='#c6ff00';c.fill();
 requestAnimationFrame(drawPreview);}
requestAnimationFrame(drawPreview);
document.querySelectorAll('[data-preset]').forEach(b=>b.onclick=()=>{document.querySelectorAll('[data-preset]').forEach(x=>x.classList.remove('on'));b.classList.add('on');
 const p=presets[b.dataset.preset];$('color').value=p[0];customImg=null;window._customPreview=null;$('imgName').textContent='';sync();});
$('color').oninput=sync;
$('hex').oninput=()=>{if(/^#[0-9a-f]{6}$/i.test($('hex').value)){$('color').value=$('hex').value;sync();}};
const drop=$('drop');drop.onclick=()=>$('file').click();
drop.ondragover=e=>{e.preventDefault();drop.classList.add('over')};drop.ondragleave=()=>drop.classList.remove('over');
drop.ondrop=e=>{e.preventDefault();drop.classList.remove('over');setFiles(e.dataTransfer.files)};
$('file').onchange=()=>setFiles($('file').files);
function setFiles(fl){files=[...fl].filter(f=>/\.osz$/i.test(f.name)).slice(0,727);
 if(!files.length){$('status').textContent='No .osz files found.';return;}
 drop.textContent=files.length===1?files[0].name:files.length+' maps selected';
 $('go').disabled=false;$('status').textContent=files.map(f=>f.name).join(' · ');}
$('imgBtn').onclick=()=>$('imgFile').click();
$('imgFile').onchange=()=>{customImg=$('imgFile').files[0]||null;
 $('imgName').textContent=customImg?customImg.name:'';
 if(customImg){const img=new Image();img.onload=()=>{window._customPreview=img;draw();};img.src=URL.createObjectURL(customImg);}};
$('go').onclick=async()=>{const fd=new FormData();files.forEach(f=>fd.append('osz',f));if(customImg)fd.append('image',customImg);fd.append('color',$('color').value);
 fd.append('blur','0');fd.append('blurOriginal','0');fd.append('border',$('border').checked?'1':'0');fd.append('resW',$('resW').value);fd.append('resH',$('resH').value);
 const t0=Date.now();const tick=setInterval(()=>{$('status').textContent='Generating '+files.length+' map(s)... '+Math.round((Date.now()-t0)/1000)+'s';},500);
 $('status').textContent='Generating...';
 const r=await fetch('/convert',{method:'POST',body:fd});
 clearInterval(tick);
 if(!r.ok){$('status').textContent='Error: '+await r.text();return;}
 const blob=await r.blob();const a=document.createElement('a');a.href=URL.createObjectURL(blob);
 a.download=files.length===1?files[0].name.replace(/\.osz$/i,'')+'-bg.osz':'osu-bg-maps.zip';a.click();
 $('status').textContent='Done. Double-click the downloaded file to import, set dim to 0%.';};
$('border').onchange=draw;
sync();
// Slow approach circles, one after another, with a real fading trail.
// All drawn by hand here, no game assets.
(function(){const c=$('anim').getContext('2d');let t=0;const trail=[];
const spots=[[90,58],[260,30],[430,64],[600,32],[770,62],[940,34],[1050,58]];
const step=0.95;
function frame(){t+=0.016;c.clearRect(0,0,1120,100);
 const cycle=spots.length*step+0.8, tt=t%cycle;
 spots.forEach((p,i)=>{const local=tt-i*step;
  if(local<-step||local>1.5)return;
  const ph=Math.max(0,Math.min(1,local/step));
  const fade=local>step?Math.max(0,1-(local-step)/0.5):1;
  c.beginPath();c.arc(p[0],p[1],15,0,7);
  c.strokeStyle=i%2?'#d2dcff':'#fff2dc';c.lineWidth=4;c.globalAlpha=fade;c.stroke();
  if(local<=step){c.beginPath();c.arc(p[0],p[1],15+42*(1-ph),0,7);
   c.strokeStyle='#c6ff00';c.lineWidth=2;c.globalAlpha=(0.25+0.75*ph)*fade;c.stroke();}
  c.globalAlpha=1;});
 const idx=Math.min(spots.length-1,Math.floor(tt/step));
 const frac=Math.min(1,(tt-idx*step)/step);
 const a=spots[Math.max(0,idx-1)],b=spots[idx];
 const e=frac<0.5?2*frac*frac:1-Math.pow(-2*frac+2,2)/2;
 const cx=a[0]+(b[0]-a[0])*e, cy=a[1]+(b[1]-a[1])*e;
 trail.push([cx,cy]);if(trail.length>26)trail.shift();
 trail.forEach((p,i)=>{const k=i/trail.length;
  c.beginPath();c.arc(p[0],p[1],2+6*k,0,7);
  c.fillStyle='#00e5ff';c.globalAlpha=k*0.55;c.fill();});
 c.globalAlpha=1;
 c.beginPath();c.arc(cx,cy,9,0,7);c.fillStyle='#c6ff00';c.fill();
 requestAnimationFrame(frame);}frame();})();
</script></body></html>`

func overlayPNG(w, h int, c color.NRGBA, border bool, borderAlpha uint8) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	if border {
		scale := float64(w) / 1366.0
		x0, y0 := int(245*scale), int(62*scale)
		x1, y1 := int(1121*scale), int(732*scale)
		t := int(3 * scale)
		if t < 1 {
			t = 1
		}
		bc := color.NRGBA{255, 255, 255, borderAlpha}
		if int(c.R)+int(c.G)+int(c.B) > 380 && c.A > 90 {
			bc = color.NRGBA{20, 20, 20, borderAlpha}
		}
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if x < x0+t || x > x1-t || y < y0+t || y > y1-t {
					img.SetNRGBA(x, y, bc)
				}
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func parseHex(s string) (color.RGBA, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return color.RGBA{}, fmt.Errorf("bad colour")
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.RGBA{}, err
	}
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}, nil
}

func pct(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	if n < 0 {
		n = 0
	}
	if n > 100 {
		n = 100
	}
	return n
}

var bgRef = regexp.MustCompile(`(?m)^0,0,"([^"]+)"`)

type options struct {
	col          color.RGBA
	custom       []byte
	blur         int
	blurOriginal bool
	border       bool
	resW, resH   int
}

func encodeImage(name string, img image.Image) []byte {
	var buf bytes.Buffer
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".jpg" || ext == ".jpeg" {
		_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 92})
	} else {
		_ = png.Encode(&buf, img)
	}
	return buf.Bytes()
}

// stretchImage resizes (stretches, no crop) any image to 1920x1080.
func stretchImage(src image.Image) *image.NRGBA {
	sb := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, 1920, 1080))
	for y := 0; y < 1080; y++ {
		for x := 0; x < 1920; x++ {
			fx := float64(sb.Min.X) + float64(x)*float64(sb.Dx())/1920.0
			fy := float64(sb.Min.Y) + float64(y)*float64(sb.Dy())/1080.0
			x0, y0 := int(fx), int(fy)
			x1, y1 := x0+1, y0+1
			if x1 >= sb.Max.X {
				x1 = sb.Max.X - 1
			}
			if y1 >= sb.Max.Y {
				y1 = sb.Max.Y - 1
			}
			tx, ty := fx-float64(x0), fy-float64(y0)
			c00 := color.NRGBAModel.Convert(src.At(x0, y0)).(color.NRGBA)
			c10 := color.NRGBAModel.Convert(src.At(x1, y0)).(color.NRGBA)
			c01 := color.NRGBAModel.Convert(src.At(x0, y1)).(color.NRGBA)
			c11 := color.NRGBAModel.Convert(src.At(x1, y1)).(color.NRGBA)
			blend := func(a, b, c, d uint8) uint8 {
				top := float64(a)*(1-tx) + float64(b)*tx
				bot := float64(c)*(1-tx) + float64(d)*tx
				return uint8(top*(1-ty) + bot*ty)
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				blend(c00.R, c10.R, c01.R, c11.R),
				blend(c00.G, c10.G, c01.G, c11.G),
				blend(c00.B, c10.B, c01.B, c11.B), 255})
		}
	}
	return dst
}

// boxBlur is a separable sliding-window blur, radius in pixels.
func boxBlurSmall(img *image.NRGBA, radius int) *image.NRGBA {
	if radius <= 0 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	tmp := image.NewNRGBA(image.Rect(0, 0, w, h))
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	pass := func(src, dst *image.NRGBA, horizontal bool) {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				var sr, sg, sb, n int
				for k := -radius; k <= radius; k++ {
					xx, yy := x, y
					if horizontal {
						xx += k
					} else {
						yy += k
					}
					if xx < 0 || xx >= w || yy < 0 || yy >= h {
						continue
					}
					c := src.NRGBAAt(xx, yy)
					sr += int(c.R)
					sg += int(c.G)
					sb += int(c.B)
					n++
				}
				dst.SetNRGBA(x, y, color.NRGBA{uint8(sr / n), uint8(sg / n), uint8(sb / n), 255})
			}
		}
	}
	pass(img, tmp, true)
	pass(tmp, out, false)
	return out
}

func drawBorder(img *image.NRGBA, resW, resH int) {
	if resW <= 0 || resH <= 0 {
		resW, resH = 1920, 1080
	}
	// Playfield (circle centres) is 512x384 osu!px, centred horizontally,
	// top offset 56/480 of screen height in stable. Map that rectangle
	// from the user's resolution onto the 1920x1080 background, expanded
	// a little so whole circles stay inside.
	aspect := float64(resW) / float64(resH)
	pfW := 512.0 / 640.0 // fraction of a 4:3 width
	if aspect > 4.0/3.0 {
		pfW = (4.0 / 3.0) / aspect * 0.8
	}
	pfH := 384.0 / 480.0
	x0 := int((1-pfW)/2*1920) - 40
	x1 := int((1+pfW)/2*1920) + 40
	y0 := int(56.0/480.0*1080) - 40
	y1 := int((56.0/480.0+pfH)*1080) + 40
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > 1919 {
		x1 = 1919
	}
	if y1 > 1079 {
		y1 = 1079
	}
	bc := color.NRGBA{128, 128, 128, 255}
	t := 4
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if x < x0+t || x > x1-t || y < y0+t || y > y1-t {
				img.SetNRGBA(x, y, bc)
			}
		}
	}
}

func makeBackground(name string, original []byte, o options) ([]byte, error) {
	var img *image.NRGBA
	switch {
	case o.custom != nil:
		src, _, err := image.Decode(bytes.NewReader(o.custom))
		if err != nil {
			return nil, fmt.Errorf("custom image could not be read (use PNG, JPG or GIF)")
		}
		img = stretchImage(src)
	case o.blurOriginal:
		src, _, err := image.Decode(bytes.NewReader(original))
		if err != nil {
			return nil, fmt.Errorf("original background could not be read for blur")
		}
		img = stretchImage(src)
	default:
		img = image.NewNRGBA(image.Rect(0, 0, 1920, 1080))
		c := color.NRGBA{o.col.R, o.col.G, o.col.B, 255}
		for y := 0; y < 1080; y++ {
			for x := 0; x < 1920; x++ {
				img.SetNRGBA(x, y, c)
			}
		}
	}
	if o.blur > 0 && (o.custom != nil || o.blurOriginal) {
		// Blur at quarter size then upscale: same look, ~16x faster.
		small := image.NewNRGBA(image.Rect(0, 0, 480, 270))
		for y := 0; y < 270; y++ {
			for x := 0; x < 480; x++ {
				small.SetNRGBA(x, y, img.NRGBAAt(x*4, y*4))
			}
		}
		r := o.blur / 4
		if r < 1 {
			r = 1
		}
		// boxBlur assumes 1920x1080, so blur via a scaled copy trick:
		// temporarily blur the small image with its own dimensions.
		small = boxBlurSmall(small, r)
		img = stretchImage(small)
	}
	if o.border {
		drawBorder(img, o.resW, o.resH)
	}
	return encodeImage(name, img), nil
}

// convert replaces beatmap background images inside an .osz with a solid
// colour, rrtyui-style. .osu files are copied byte-identical, so the
// beatmap checksum (and score/pp submission) is unchanged.
func convert(data []byte, col color.RGBA, alphaPct int, border bool, borderPct int) ([]byte, error) {
	return convertOpts(data, options{col: col})
}

func convertOpts(data []byte, o options) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("not a valid .osz (zip) file")
	}
	contents := map[string][]byte{}
	var order []string
	hasOsu := false
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		contents[f.Name] = b
		order = append(order, f.Name)
		if strings.HasSuffix(strings.ToLower(f.Name), ".osu") {
			hasOsu = true
		}
	}
	if !hasOsu {
		return nil, fmt.Errorf("no .osu difficulty inside: this is not a beatmap (.osz). Skins are .osk, maps are .osz")
	}
	// Collect background image filenames referenced by difficulties.
	bgs := map[string]bool{}
	for name, b := range contents {
		if strings.HasSuffix(strings.ToLower(name), ".osu") {
			for _, m := range bgRef.FindAllSubmatch(b, -1) {
				bgs[strings.ToLower(string(m[1]))] = true
				bgs[strings.ToLower(filepath.Base(string(m[1])))] = true
			}
		}
	}
	if len(bgs) == 0 {
		return nil, fmt.Errorf("no background image reference found in this map")
	}
	// Blend chosen colour with opacity over black, then make it solid:
	// a beatmap background has no transparency in gameplay.
	replaced := 0
	bgCache := map[string][]byte{}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, name := range order {
		content := contents[name]
		lower := strings.ToLower(name)
		if bgs[lower] || bgs[strings.ToLower(filepath.Base(name))] {
			ext := strings.ToLower(filepath.Ext(name))
			if cached, ok := bgCache[ext]; ok && !o.blurOriginal {
				content = cached
			} else {
				content, err = makeBackground(name, content, o)
				if err != nil {
					return nil, err
				}
				bgCache[ext] = content
			}
			replaced++
		}
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(content); err != nil {
			return nil, err
		}
	}
	if replaced == 0 {
		return nil, fmt.Errorf("background file referenced by the map was not inside the .osz")
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func main() {
	port := flag.Int("port", 8765, "local port")
	noOpen := flag.Bool("no-open", false, "do not open browser")
	flag.Parse()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, ui)
	})
	http.HandleFunc("/convert", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		if err := r.ParseMultipartForm(512 << 20); err != nil {
			http.Error(w, "upload too large or broken", 400)
			return
		}
		headers := r.MultipartForm.File["osz"]
		if len(headers) == 0 {
			http.Error(w, "no .osz file", 400)
			return
		}
		if len(headers) > 727 {
			http.Error(w, "max 727 maps at once (yes, 727)", 400)
			return
		}
		col, err := parseHex(r.FormValue("color"))
		if err != nil {
			http.Error(w, "bad colour", 400)
			return
		}
		var custom []byte
		if ih := r.MultipartForm.File["image"]; len(ih) > 0 {
			f, err := ih[0].Open()
			if err != nil {
				http.Error(w, "custom image read failed", 400)
				return
			}
			custom, err = io.ReadAll(io.LimitReader(f, 50<<20))
			f.Close()
			if err != nil {
				http.Error(w, "custom image read failed", 400)
				return
			}
		}
		atoi := func(v string, def int) int {
			n, err := strconv.Atoi(v)
			if err != nil {
				return def
			}
			return n
		}
		opts := options{col: col, custom: custom,
			blur:         atoi(r.FormValue("blur"), 0),
			blurOriginal: r.FormValue("blurOriginal") == "1",
			border:       r.FormValue("border") == "1",
			resW:         atoi(r.FormValue("resW"), 1920),
			resH:         atoi(r.FormValue("resH"), 1080)}
		if opts.blur < 0 {
			opts.blur = 0
		}
		if opts.blur > 50 {
			opts.blur = 50
		}
		started := time.Now()
		defer func() { fmt.Println("convert finished in", time.Since(started)) }()
		type result struct {
			name string
			data []byte
		}
		var results []result
		var failures []string
		for _, h := range headers {
			f, err := h.Open()
			if err != nil {
				http.Error(w, "read failed: "+h.Filename, 400)
				return
			}
			data, err := io.ReadAll(io.LimitReader(f, 200<<20))
			f.Close()
			if err != nil {
				http.Error(w, "read failed: "+h.Filename, 400)
				return
			}
			out, err := convertOpts(data, opts)
			if err != nil {
				failures = append(failures, h.Filename+": "+err.Error())
				continue
			}
			name := strings.TrimSuffix(h.Filename, filepath.Ext(h.Filename)) + "-bg.osz"
			results = append(results, result{name, out})
		}
		if len(results) == 0 {
			http.Error(w, strings.Join(failures, "\n"), 400)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		if len(results) == 1 && len(failures) == 0 {
			w.Write(results[0].data)
			return
		}
		var bundle bytes.Buffer
		zw := zip.NewWriter(&bundle)
		for _, res := range results {
			fw, _ := zw.Create(res.name)
			fw.Write(res.data)
		}
		if len(failures) > 0 {
			fw, _ := zw.Create("FAILED.txt")
			fw.Write([]byte(strings.Join(failures, "\n")))
		}
		zw.Close()
		w.Write(bundle.Bytes())
	})
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	for err != nil && *port < 8785 {
		*port++
		ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	}
	if err != nil {
		fmt.Println("could not start local server:", err)
		fmt.Println("press Enter to close")
		fmt.Scanln()
		os.Exit(1)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d", *port)
	fmt.Println("OSU//BG running at", url, "- close this window to stop")
	if !*noOpen {
		switch runtime.GOOS {
		case "windows":
			exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		case "darwin":
			exec.Command("open", url).Start()
		default:
			exec.Command("xdg-open", url).Start()
		}
	}
	if err := http.Serve(ln, nil); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
