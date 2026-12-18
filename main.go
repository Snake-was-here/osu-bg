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
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

const ui = `<!doctype html><html><head><meta charset="utf-8"><title>OSU//BG</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#050607;color:#e8ffe8;font-family:Consolas,monospace;display:flex;justify-content:center;padding:40px 24px 64px}
.wrap{width:min(760px,100%)}h1{font-size:34px;letter-spacing:4px;margin:0;color:#c6ff00;text-shadow:0 0 18px #c6ff0066}
.sub{color:#8a9a8a;margin:10px 0 30px;line-height:1.6;font-size:13px}.card{border:1px solid #263026;background:#0a0d0a;padding:26px;margin-bottom:22px;clip-path:polygon(0 0,calc(100% - 18px) 0,100% 18px,100% 100%,18px 100%,0 calc(100% - 18px))}
#drop{border:1px dashed #c6ff0088;padding:34px;text-align:center;cursor:pointer;color:#c6ff00}#drop.over{background:#c6ff0014}
.row{display:flex;gap:10px;flex-wrap:wrap;align-items:center;margin:12px 0}button{background:#0a0d0a;color:#e8ffe8;border:1px solid #3a4a3a;padding:10px 16px;font-family:inherit;cursor:pointer}
button:hover,button.on{border-color:#c6ff00;color:#c6ff00;box-shadow:0 0 12px #c6ff0033}
input[type=color]{width:52px;height:38px;background:none;border:1px solid #3a4a3a}input[type=text]{background:#050607;color:#c6ff00;border:1px solid #3a4a3a;padding:10px;width:110px;font-family:inherit}
input[type=range]{accent-color:#c6ff00;flex:1}label{font-size:12px;color:#8a9a8a;letter-spacing:2px}
#go{width:100%;padding:16px;font-size:16px;letter-spacing:3px;background:#c6ff00;color:#050607;font-weight:bold;border:none}
#go:disabled{background:#263026;color:#5a6a5a;cursor:not-allowed}canvas{width:100%;border:1px solid #263026;background:#000}
.note{font-size:12px;color:#8a9a8a;line-height:1.7}.note b{color:#c6ff00}#status{color:#00e5ff;font-size:13px;min-height:18px}
.rail{position:fixed;top:0;bottom:0;width:70px;pointer-events:none;opacity:.5;
background-image:radial-gradient(circle at 35px 35px,transparent 12px,#263026 13px,transparent 14px);
background-size:70px 110px}
.rail.l{left:0}.rail.r{right:0}
.rail span{position:absolute;top:50%;left:50%;transform:translate(-50%,-50%) rotate(180deg);
writing-mode:vertical-rl;letter-spacing:6px;color:#3a4a3a;font-size:12px}
@media(max-width:900px){.rail{display:none}}
.note p{margin:0 0 14px;line-height:1.9}
</style></head><body>
<div class="rail l"><span>white · charcoal · grey · custom</span></div>
<div class="rail r"><span>727 · 727 · 727</span></div>
<div class="wrap">
<h1>OSU//BG</h1><div class="sub">swap a map background for white, charcoal, your colour or your picture. runs on your pc, nothing uploads anywhere</div>
<canvas id="anim" width="720" height="90" style="border:none;background:transparent;margin-bottom:8px"></canvas>
<div class="card"><label>1. your maps (.osz, up to 727. yes, 727)</label><div class="row"></div>
<div id="drop">drop .osz maps here, or click to pick</div><input type="file" id="file" accept=".osz" multiple hidden>
<div id="status"></div></div>
<div class="card"><label>2. pick a background</label>
<div class="row"><button data-preset="white" class="on">WHITE</button><button data-preset="charcoal">CHARCOAL</button><button data-preset="grey" style="position:relative;border:2px solid #ffb347;color:#ffb347">GREY · RRTYUI<span style="position:absolute;top:-14px;right:-8px;font-size:16px;transform:rotate(18deg)">👑</span><span style="display:block;font-size:10px;letter-spacing:1px">recommended</span></button><button data-preset="black">BLACK</button></div>
<div class="row"><input type="color" id="color" value="#ffffff"><input type="text" id="hex" value="#FFFFFF">
<button id="imgBtn" type="button">CUSTOM IMAGE</button><span id="imgName" class="note"></span>
<input type="file" id="imgFile" accept="image/png,image/jpeg,image/gif" hidden></div>
<div class="row"><label>blur <span id="blurVal">0</span></label><input type="range" id="blur" min="0" max="50" value="0"></div>
<div class="row"><label><input type="checkbox" id="blurOriginal"> blur the original background instead</label></div>
<div class="row"><label><input type="checkbox" id="border"> draw play area square on the background</label>
<label>your resolution</label><input type="text" id="resW" value="1920" style="width:70px"><span>×</span><input type="text" id="resH" value="1080" style="width:70px"></div>
<div class="note">custom image tip: use 1920×1080 (16:9). other sizes get stretched to fit, no cropping.</div>
<canvas id="prev" width="720" height="300"></canvas></div>
<button id="go" disabled>GENERATE</button>
<div class="card note" style="margin-top:16px"><b>How it works:</b> like rrtyui, this replaces the <b>beatmap background image</b> inside the .osz with a solid colour. The .osu difficulty files stay byte-identical, so the beatmap checksum does not change and scores / pp submit normally. Import the generated .osz into osu! stable and set background dim to <b>0%</b> so you see the new background. If the map is already imported, osu! may keep the old copy: delete the old mapset in-game first, then import. Storyboards and videos can still cover the background.</div>
<div class="note" style="margin-top:18px;border-top:1px solid #263026;padding-top:14px">
<p><b>Privacy:</b> OSU//BG runs 100% locally on your computer. It collects no data, has no analytics, no accounts and makes no network requests. Your files never leave your machine.</p>
<p><b>Disclaimer:</b> fan-made tool, not affiliated with osu! or ppy Pty Ltd. Provided as-is, without warranty; use at your own risk and keep backups of your original maps. The authors are not responsible for lost files, rejected scores or account actions.</p>
<p><b>Rules note:</b> in theory this violates nothing: it only swaps the background image, like background dim or a skin. Difficulty (.osu) files stay byte-identical, gameplay, timing and hit objects are untouched, so the beatmap checksum and score submission are unchanged. This is not legal advice and osu! staff have the final say on their rules.</p></div>
</div><script>
let files=[];let customImg=null;const $=id=>document.getElementById(id);
const presets={white:['#ffffff',100],charcoal:['#2b2b2b',100],grey:['#808080',100],black:['#000000',100]};
function sync(){ $('hex').value=$('color').value.toUpperCase(); draw(); }
function draw(){const c=$('prev').getContext('2d');c.fillStyle='#000';c.fillRect(0,0,720,300);
 c.filter='blur('+($('blur')?$('blur').value/3:0)+'px)';
 const a=1;if(window._customPreview){c.drawImage(window._customPreview,0,0,720,300);}
 else{c.fillStyle=$('color').value;c.fillRect(-20,-20,760,340);}c.filter='none';
 if($('border')&&$('border').checked){c.strokeStyle='rgba(128,128,128,0.9)';c.lineWidth=3;c.strokeRect(130,24,460,252);}
 const cols=(!window._customPreview&&a>0.35)?['#1e3cc8','#c81e3c']:['#fff2dc','#d2dcff'];
 [[250,110],[390,80],[500,170],[330,210]].forEach((p,i)=>{c.beginPath();c.arc(p[0],p[1],34,0,7);c.strokeStyle=cols[i%2];c.lineWidth=7;c.stroke();
 c.beginPath();c.arc(p[0],p[1],52,0,7);c.strokeStyle=cols[i%2];c.lineWidth=3;c.globalAlpha=.7;c.stroke();c.globalAlpha=1;});
 c.beginPath();c.arc(440,130,9,0,7);c.fillStyle='#c6ff00';c.fill();}
document.querySelectorAll('[data-preset]').forEach(b=>b.onclick=()=>{document.querySelectorAll('[data-preset]').forEach(x=>x.classList.remove('on'));b.classList.add('on');
 const p=presets[b.dataset.preset];$('color').value=p[0];customImg=null;window._customPreview=null;$('imgName').textContent='';sync();});
['color'].forEach(id=>$(id).oninput=sync);
$('hex').oninput=()=>{if(/^#[0-9a-f]{6}$/i.test($('hex').value)){$('color').value=$('hex').value;sync();}};
const drop=$('drop');drop.onclick=()=>$('file').click();
drop.ondragover=e=>{e.preventDefault();drop.classList.add('over')};drop.ondragleave=()=>drop.classList.remove('over');
drop.ondrop=e=>{e.preventDefault();drop.classList.remove('over');setFiles(e.dataTransfer.files)};
$('file').onchange=()=>setFiles($('file').files);
function setFiles(fl){files=[...fl].filter(f=>/\.osz$/i.test(f.name)).slice(0,727);
 if(!files.length){$('status').textContent='no .osz files found';return;}
 drop.textContent=files.length===1?files[0].name:files.length+' maps selected';
 $('go').disabled=false;
 $('status').textContent=files.map(f=>f.name).join(' · ');}
$('imgBtn').onclick=()=>$('imgFile').click();
$('imgFile').onchange=()=>{customImg=$('imgFile').files[0]||null;
 $('imgName').textContent=customImg?customImg.name+' (click CUSTOM IMAGE again to change, preset colour clears it)':'';
 if(customImg){const img=new Image();img.onload=()=>{window._customPreview=img;draw();};img.src=URL.createObjectURL(customImg);}};
$('go').onclick=async()=>{const fd=new FormData();files.forEach(f=>fd.append('osz',f));if(customImg)fd.append('image',customImg);fd.append('color',$('color').value);
 fd.append('blur',$('blur').value);fd.append('blurOriginal',$('blurOriginal').checked?'1':'0');fd.append('border',$('border').checked?'1':'0');fd.append('resW',$('resW').value);fd.append('resH',$('resH').value);
 $('status').textContent='generating...';
 const r=await fetch('/convert',{method:'POST',body:fd});
 if(!r.ok){$('status').textContent='error: '+await r.text();return;}
 const blob=await r.blob();const a=document.createElement('a');a.href=URL.createObjectURL(blob);
 a.download=files.length===1?files[0].name.replace(/\.osz$/i,'')+'-bg.osz':'osu-bg-maps.zip';a.click();
 $('status').textContent='done. double-click the downloaded .osz to import into osu! stable, set dim to 0%';};
$('blur').oninput=()=>{$('blurVal').textContent=$('blur').value;draw();};
$('border').onchange=draw;$('blurOriginal').onchange=draw;
sync();
// tiny approach-circle animation: circles appear one after another
// in a jump pattern, ring shrinks, cursor follows. drawn by hand.
(function(){const c=$('anim').getContext('2d');let t=0;
const spots=[[80,55],[190,28],[300,62],[410,30],[520,60],[630,32]];
function frame(){t+=0.016;c.clearRect(0,0,720,90);
 const cycle=spots.length*0.55, tt=t%cycle;
 spots.forEach((p,i)=>{const local=tt-i*0.55;
  if(local<-0.55||local>1.1)return;
  const ph=Math.max(0,Math.min(1,local/0.55));
  const r=14+40*(1-ph);
  c.beginPath();c.arc(p[0],p[1],14,0,7);
  c.strokeStyle=i%2?'#d2dcff':'#fff2dc';c.lineWidth=4;
  c.globalAlpha=local>0.55?Math.max(0,1-(local-0.55)/0.4):1;c.stroke();
  if(local<=0.55){c.beginPath();c.arc(p[0],p[1],r,0,7);
   c.strokeStyle='#c6ff00';c.lineWidth=2;c.globalAlpha=0.3+0.7*ph;c.stroke();}
  c.globalAlpha=1;});
 const idx=Math.min(spots.length-1,Math.floor(tt/0.55));
 const frac=(tt-idx*0.55)/0.55;
 const a=spots[Math.max(0,idx-1)],b=spots[idx];
 const cx=a[0]+(b[0]-a[0])*Math.min(1,frac*1.6);
 const cy=a[1]+(b[1]-a[1])*Math.min(1,frac*1.6);
 c.beginPath();c.moveTo(cx-34,cy+8);c.lineTo(cx,cy);
 c.strokeStyle='#00e5ff';c.lineWidth=3;c.stroke();
 c.beginPath();c.arc(cx,cy,8,0,7);c.fillStyle='#c6ff00';c.fill();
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
func boxBlur(img *image.NRGBA, radius int) *image.NRGBA {
	if radius <= 0 {
		return img
	}
	w, h := 1920, 1080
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
		img = boxBlur(img, o.blur)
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
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, name := range order {
		content := contents[name]
		lower := strings.ToLower(name)
		if bgs[lower] || bgs[strings.ToLower(filepath.Base(name))] {
			content, err = makeBackground(name, content, o)
			if err != nil {
				return nil, err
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
	if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", *port), nil); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
