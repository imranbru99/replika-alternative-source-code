package app

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
)

// Part is one group of choices in the portrait builder.
type Part struct {
	Key, Label string
	Names      []string
	Colors     []string
}

var skins = []string{"#fbdcc4", "#eebd96", "#cf9468", "#a56b43", "#74462c", "#9fd3c1", "#a9b8ea", "#f3c44e"}
var hairs = []string{"#2a2230", "#6b4226", "#b8743a", "#efc65a", "#d4452c", "#dfe4ea", "#2f8f83", "#5a63c7"}
var cloth = []string{"#e2492f", "#ffc83d", "#2f8f83", "#2c4a8c", "#f6f3ea", "#3b3340", "#ef8fa5", "#7fb347"}
var backs = []string{"#ffd97a", "#8fd3e8", "#f7a08c", "#bfe08a", "#c9c3f0", "#f2efe6"}

// Parts lists the choices in the order in which a look stores them.
var Parts = []Part{
	{Key: "skin", Label: "Skin", Colors: skins},
	{Key: "hair", Label: "Hair", Names: []string{"Short", "Long", "Curly", "Bun", "Spiky", "None", "Bob", "Leaves"}},
	{Key: "haircolor", Label: "Hair colour", Colors: hairs},
	{Key: "eyes", Label: "Eyes", Names: []string{"Dots", "Bright", "Laughing", "Wide", "Sleepy"}},
	{Key: "mouth", Label: "Mouth", Names: []string{"Smile", "Grin", "Small", "Crooked"}},
	{Key: "extra", Label: "Extra", Names: []string{"Nothing", "Glasses", "Freckles", "Hat", "Scarf", "Antennae", "Cat ears"}},
	{Key: "top", Label: "Clothes", Names: []string{"Plain", "Stripes", "Collar", "Dungarees", "Dots"}},
	{Key: "topcolor", Label: "Colour of clothes", Colors: cloth},
	{Key: "back", Label: "Background", Colors: backs},
}

func (p Part) size() int { return len(p.Names) + len(p.Colors) }

// Look reads a stored look. Missing or wrong values become the first choice.
func Look(s string) []int {
	out := make([]int, len(Parts))
	for i, v := range strings.Split(s, "-") {
		if n, err := strconv.Atoi(v); i < len(out) && err == nil && n >= 0 && n < Parts[i].size() {
			out[i] = n
		}
	}
	return out
}

func lookText(v []int) string {
	out := make([]string, len(v))
	for i, n := range v {
		out[i] = strconv.Itoa(n)
	}
	return strings.Join(out, "-")
}

// lookFor invents a look from a name, always the same for the same name.
func lookFor(name string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	n, v := h.Sum32(), make([]int, len(Parts))
	for i, p := range Parts {
		v[i] = int(n>>(i*3)%997) % p.size()
	}
	return lookText(v)
}

// Avatar draws a portrait. Mood is "", think, smile or care.
func Avatar(look, mood string) string {
	v := Look(look)
	skin, hc, tc, bg := skins[v[0]], hairs[v[2]], cloth[v[7]], backs[v[8]]
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f, a...) }
	w(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 240 240"><defs><clipPath id="r"><rect width="240" height="240"/></clipPath><clipPath id="t"><path d="M32 242C32 196 74 178 120 178S208 196 208 242Z"/></clipPath></defs><g clip-path="url(#r)" stroke-linecap="round" stroke-linejoin="round"><rect width="240" height="240" fill="%s"/>`, bg)
	switch v[8] % 3 {
	case 0:
		w(`<circle cx="190" cy="52" r="30" fill="#fff" opacity=".55"/>`)
	case 1:
		w(`<path d="M-10 190Q50 130 110 176T260 160V250H-10Z" fill="#fff" opacity=".45"/>`)
	case 2:
		w(`<g fill="#fff" opacity=".55"><circle cx="34" cy="44" r="9"/><circle cx="204" cy="84" r="9"/><circle cx="44" cy="134" r="9"/><circle cx="176" cy="26" r="9"/><circle cx="212" cy="164" r="9"/></g>`)
	}
	switch v[1] { // hair behind the head
	case 1:
		w(`<path d="M64 112C56 42 184 42 176 112L186 192Q120 210 54 192Z" fill="%s"/>`, hc)
	case 2:
		for _, p := range [][3]int{{74, 92, 25}, {84, 62, 25}, {110, 44, 25}, {138, 46, 25}, {160, 66, 25}, {168, 96, 23}, {70, 118, 19}, {172, 120, 19}} {
			w(`<circle cx="%d" cy="%d" r="%d" fill="%s"/>`, p[0], p[1], p[2], hc)
		}
	case 3:
		w(`<circle cx="120" cy="36" r="22" fill="%s"/>`, hc)
	case 6:
		w(`<path d="M64 108C58 42 182 42 176 108L178 150Q170 160 150 158H90Q70 160 62 150Z" fill="%s"/>`, hc)
	}
	if v[5] == 6 {
		w(`<path d="M74 82L70 34L108 58ZM166 82L170 34L132 58Z" fill="%s"/><path d="M80 68L78 48L95 58ZM160 68L162 48L145 58Z" fill="#fff" opacity=".5"/>`, skin)
	}
	if v[5] == 5 {
		w(`<path d="M104 62Q100 34 84 26M136 62Q140 34 156 26" fill="none" stroke="#3b3340" stroke-width="5"/><circle cx="83" cy="24" r="8" fill="%s"/><circle cx="157" cy="24" r="8" fill="%s"/>`, hc, hc)
	}
	w(`<path d="M102 144H138V186Q120 204 102 186Z" fill="%s"/><path d="M102 164Q120 176 138 164V172Q120 184 102 172Z" fill="#000" opacity=".12"/>`, skin)
	w(`<path d="M32 242C32 196 74 178 100 178Q120 200 140 178C166 178 208 196 208 242Z" fill="%s"/><g clip-path="url(#t)">`, tc)
	switch v[6] {
	case 1:
		w(`<path d="M20 206H220M20 226H220" stroke="#fff" stroke-width="8" opacity=".75"/><path d="M100 178Q120 200 140 178V170H100Z" fill="%s"/>`, skin)
	case 2:
		w(`<path d="M98 176L88 200L112 206L120 194L128 206L152 200L142 176L120 196Z" fill="#fff"/>`)
	case 3:
		w(`<path d="M78 178V214H162V178M78 212H162V250H78Z" fill="none" stroke="#2c4a8c" stroke-width="13"/><path d="M78 212H162V250H78Z" fill="#2c4a8c"/>`)
	case 4:
		w(`<g fill="#fff" opacity=".8"><circle cx="66" cy="218" r="6"/><circle cx="94" cy="208" r="6"/><circle cx="120" cy="224" r="6"/><circle cx="148" cy="208" r="6"/><circle cx="176" cy="218" r="6"/></g>`)
	}
	w(`</g><circle cx="73" cy="114" r="11" fill="%s"/><circle cx="167" cy="114" r="11" fill="%s"/><ellipse cx="120" cy="108" rx="47" ry="53" fill="%s"/><g fill="#e2492f" opacity=".2"><ellipse cx="90" cy="126" rx="9" ry="6"/><ellipse cx="150" cy="126" rx="9" ry="6"/></g>`, skin, skin, skin)
	brow := map[string]string{"think": "M91 90Q100 84 109 89M131 84Q140 80 149 86", "care": "M91 88Q100 82 109 86M131 86Q140 82 149 88"}[mood]
	if brow != "" {
		w(`<path d="%s" fill="none" stroke="#2a2230" stroke-width="4" opacity=".8"/>`, brow)
	}
	eyes := v[3]
	if mood == "smile" {
		eyes = 2
	}
	switch eyes {
	case 0:
		w(`<circle cx="100" cy="106" r="5" fill="#2a2230"/><circle cx="140" cy="106" r="5" fill="#2a2230"/>`)
	case 1:
		w(`<g fill="#2a2230"><ellipse cx="100" cy="106" rx="6.500" ry="8.500"/><ellipse cx="140" cy="106" rx="6.500" ry="8.500"/></g><circle cx="102" cy="103" r="2.500" fill="#fff"/><circle cx="142" cy="103" r="2.500" fill="#fff"/>`)
	case 2:
		w(`<path d="M91 108Q100 97 109 108M131 108Q140 97 149 108" fill="none" stroke="#2a2230" stroke-width="5"/>`)
	case 3:
		w(`<g fill="#fff" stroke="#2a2230" stroke-width="2.500"><circle cx="100" cy="106" r="11"/><circle cx="140" cy="106" r="11"/></g><circle cx="101" cy="107" r="5" fill="#2a2230"/><circle cx="139" cy="107" r="5" fill="#2a2230"/>`)
	case 4:
		w(`<path d="M91 105H109M131 105H149" stroke="#2a2230" stroke-width="4"/><path d="M94 106Q100 114 106 106ZM134 106Q140 114 146 106Z" fill="#2a2230"/>`)
	}
	w(`<path d="M120 112Q124 121 118 122" fill="none" stroke="#000" stroke-opacity=".28" stroke-width="3.500"/>`)
	m := map[string]string{"think": "M113 139H129", "care": "M109 140Q120 137 131 140"}[mood]
	switch {
	case m != "":
		w(`<path d="%s" fill="none" stroke="#2a2230" stroke-width="4"/>`, m)
	case v[4] == 1:
		w(`<path d="M103 133H137Q134 152 120 152T103 133Z" fill="#7a1f2b" stroke="#2a2230" stroke-width="3"/><path d="M106 135H134L132 140H108Z" fill="#fff"/>`)
	case v[4] == 2:
		w(`<path d="M113 138Q120 143 127 138" fill="none" stroke="#2a2230" stroke-width="4"/>`)
	case v[4] == 3:
		w(`<path d="M106 139Q122 146 135 133" fill="none" stroke="#2a2230" stroke-width="4"/>`)
	default:
		w(`<path d="M104 134Q120 151 136 134" fill="none" stroke="#2a2230" stroke-width="4"/>`)
	}
	switch v[1] { // hair in front
	case 0, 3:
		w(`<path d="M70 108C62 58 92 46 120 46S178 58 170 108C164 84 150 76 120 78S76 84 70 108Z" fill="%s"/>`, hc)
	case 1:
		w(`<path d="M69 112C62 56 96 46 124 46S178 58 171 112C166 88 152 82 132 66C116 86 78 84 69 112Z" fill="%s"/>`, hc)
	case 2:
		w(`<g fill="%s"><circle cx="92" cy="66" r="16"/><circle cx="116" cy="58" r="17"/><circle cx="142" cy="64" r="17"/></g>`, hc)
	case 4:
		w(`<path d="M70 104L62 66L84 74L82 40L106 58L120 28L134 58L158 40L156 74L178 66L170 104Q150 76 120 78T70 104Z" fill="%s"/>`, hc)
	case 6:
		w(`<path d="M69 100C64 56 94 46 120 46S176 56 171 100L166 92H74Z" fill="%s"/>`, hc)
	case 7:
		w(`<g fill="%s"><path d="M120 64Q96 44 104 14Q130 30 120 64Z"/><path d="M116 64Q80 62 72 34Q106 32 116 64Z"/><path d="M124 64Q160 62 168 34Q134 32 124 64Z"/></g>`, hc)
	}
	switch v[5] {
	case 1:
		w(`<g fill="#fff" fill-opacity=".3" stroke="#2a2230" stroke-width="4"><circle cx="99" cy="107" r="16"/><circle cx="141" cy="107" r="16"/></g><path d="M115 105Q120 101 125 105" fill="none" stroke="#2a2230" stroke-width="4"/>`)
	case 2:
		w(`<g fill="#8a4b2a" opacity=".6"><circle cx="86" cy="120" r="2.200"/><circle cx="94" cy="124" r="2.200"/><circle cx="101" cy="119" r="2.200"/><circle cx="139" cy="119" r="2.200"/><circle cx="146" cy="124" r="2.200"/><circle cx="154" cy="120" r="2.200"/></g>`)
	case 3:
		w(`<path d="M50 72Q120 48 190 72Q196 80 186 82Q120 64 54 82Q44 80 50 72Z" fill="#3b3340"/><path d="M80 66Q80 22 120 22T160 66Q120 54 80 66Z" fill="#3b3340"/><path d="M80 66Q120 53 160 66L160 57Q120 44 80 57Z" fill="%s"/>`, tc)
	case 4:
		w(`<path d="M82 166Q120 194 158 166L164 184Q120 212 76 184Z" fill="%s"/><path d="M136 188L166 184L172 236L144 238Z" fill="%s"/><path d="M144 224L171 221" stroke="#fff" stroke-width="4" opacity=".7"/>`, hc, hc)
	}
	w(`</g></svg>`)
	return b.String()
}
