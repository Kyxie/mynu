# Mynu illustrations

Page illustrations ship as WebP. Keep high-resolution originals here as PNG. Browser and installation icons ship as PNG for compatibility with platform icon pickers.

## Typeface

The original `CodeNewRoman.zip` and `hanchanhuoheiti.otf` are stored locally alongside this document. Code New Roman Mono supplies regular and bold Latin text in WOFF2. Hanchan Huoheiti supplies Chinese characters and punctuation from a single static face. The browser synthesizes bold from that face when the interface requests it. Its WOFF file retains the full character map and loads in Chromium versions with a smaller WOFF2 decoding limit. The PWA downloads and caches it when needed. The [Code New Roman license](../../frontend/public/licenses/code-new-roman.txt) and [Hanchan Huoheiti license](../../frontend/public/licenses/hanchanhuoheiti.txt) ship with the app.

## Empty menu

[Original transparent PNG](steaming-pot.png) · [WebP for the PWA](../../frontend/public/steaming-pot.webp)

The built-in ImageGen tool used the last five supplied photo and illustration pairs as style references. Only the illustrated halves guided the rendering. The following prompt produced the pot.

> Create one standalone illustration for a recipe app on a transparent square canvas. The attached diptychs are references for drawing technique ONLY. Study the lower half of each, especially the hand-drawn stacked breads, the white feathers, and the wicker basket. Transfer that exact lively charcoal, colored pencil and coarse wax crayon look to a completely different subject.

> Draw one little steaming Japanese donabe on a compact square tabletop burner, seen from the front and slightly above. The plump, low, round earthenware cooking pot has two small stout loop handles, a warm ivory domed ceramic lid with a short toasted brown knob in the center, and a honey ochre and terracotta clay belly with a few natural dark speckles. Three curling wisps of steam drawn in thick creamy white crayon rise just above the lid. Below, show just enough of the warm cream square portable stove with rounded corners and a dark circular cast iron trivet to ground the pot. Keep the stove facing forward, centered under the pot, narrower than the span of the handles. Let the lid catch the light from the upper left. Warm, simple, inviting home cooking.

> Confident, spontaneous, broken near-black charcoal contours with varied pressure, quick doubled pencil strokes, loose angular hatching, bold patches of golden ochre, burnt sienna, peach and ivory wax crayon rubbed across the tooth of the page. Leave small irregular flecks of cream paper showing WITHIN the colored forms and expressive bright highlights. A hand-drawn sketch with believable volume, readable at 140 pixels. No polished gradients, vector shapes, watercolor washes, 3D rendering or cartoon face.

> Only the pot, its steam and stove. One centered compact silhouette filling around 88 percent of the square with a clear transparent margin on all sides, no cropping. Use real transparent alpha outside the subject and between steam strokes, with opaque creamy highlights inside the drawing. No white sticker edge, background paper rectangle, shadow on the ground, surrounding marks, decorative doodles, stars, hearts, words, lettering, numbers, signature, watermark, people, photo, double panel or UI.

## Today's empty meals

[Transparent WebP for the PWA](../../frontend/public/empty-bowl.webp)

The built-in ImageGen tool drew the bowl with the steaming pot as its sole style reference.

> Draw one small, deep hand-thrown Japanese everyday rice bowl with a visibly empty ivory glazed interior, a short terracotta foot, and an ochre and burnt sienna exterior. View it slightly from above and directly in front, with a subtly uneven oval rim and a gently rounded body. Match the donabe's coarse wax crayon drag on paper tooth, thick pressure-varied charcoal contours, doubled loose contour segments, quick diagonal colored-pencil hatching, ivory wax highlights, and bold patches of burnt orange, golden ochre, and warm cream.
>
> Center the bowl on a transparent square canvas and keep the cream inside the bowl opaque. No stove, lid, handles, steam, food, face, decoration, lettering, shadow, sticker edge, polished gradient, watercolor, paper background, or app UI.

## Default avatar

[Transparent WebP for the PWA](../../frontend/public/smiling-plate.webp)

The built-in ImageGen tool drew the smiling plate with the pot as a style reference using this prompt.

> Create a single square default avatar illustration for the Mynu home cooking app. The supplied steaming pot illustration is a style reference only. Draw a single round ivory ceramic dinner plate viewed directly from overhead, with a broad honey-ochre and burnt terracotta rim, a gently recessed warm cream center, and a happy smiley face drawn directly in the plate's center: two bold charcoal dot eyes and one broad upward curved charcoal smile. Use the reference's pressure-varied broken charcoal contours, short diagonal colored-pencil hatching, coarse wax crayon dragged across paper tooth, ivory wax highlights, and visibly hand-drawn unevenness. Keep the smile very simple, high contrast and clearly legible at 32 pixels. Center the whole nearly circular plate precisely, fill roughly 88 percent of the square, and keep equal clear space on all sides for a circular avatar crop. The plate itself is opaque with color and texture. Outside the plate use genuine transparency, including all four corners. One object only. No words, letters, utensils, surface, cast shadow, outer badge, or additional decoration. Preserve a convincing dinner-plate rim, and a warm, playful character.

## App cover

[Original transparent PNG](dog-bowl-cover.png) · [Frying pan reference](frying-pan.png)

The dog bowl is the [32 px favicon](../../frontend/public/favicon.png) and the [180 px Apple touch icon](../../frontend/public/apple-touch-icon.png). The [web app manifest](../../frontend/public/manifest.webmanifest) provides 192 px and 512 px installation icons and a separate maskable 512 px icon. Installation icons use the cream theme background. The maskable artwork fits inside the central 80 percent safe circle.

Built-in ImageGen isolated the dog bowl from the earlier cover and matched the angle of the frying pan and steaming pot.

> Use case: precise-object-edit. Revise the Mynu app cover (image 1) so the only object is its empty ceramic dog feeding bowl. Remove the entire golden retriever and all fur, restore the small occluded part of the back rim, and keep the distinctive low, broad, outward-flared pet bowl base, burnt terracotta exterior, warm ivory interior and chunky lip. Match the camera elevation and front orientation of the cookware references (image 2 is the frying pan and image 3 is the donabe). Use the frying pan's circular opening as the exact perspective guide: a broad nearly horizontal ellipse approximately twice as wide as it is tall, seen from straight in front with the viewpoint about 30 degrees above horizontal. Show both the empty interior and the short terracotta front wall below the near rim, with the front wall about one quarter of the opening ellipse's height as on the frying pan. The bowl is upright and level, with no diagonal tilt. Match the donabe and frying pan's pressure-varied, broken near-black charcoal outlines, scratchy diagonal colored pencil hatching, coarse dry wax crayon grain, and opaque warm cream highlights. Center the whole bowl on a square canvas with comfortable clear margins, approximately 80 percent of canvas width. Keep true transparent alpha outside the bowl. The deliverable contains a single complete dog bowl with no dog, handle, food, decorations, paw print, lettering, background, ground line, or cast shadow.

## Dish photo prompt

The earlier illustration prompt below describes the original visual direction. The current AI cover prompt in [cover.go](../../backend/internal/service/cover.go) uses the dish photo and plate as optional references and draws only the food, which the app displays on the selected plate.

> Draw the food in the supplied photograph as a standalone hand-drawn illustration. Preserve its actual ingredients, portions, arrangement, serving vessel, viewing angle, dominant colors and direction of light. Keep the visible details that make this particular homemade dish recognizable. Exclude the surrounding table, people and unrelated props. Do not add ingredients, garnishes, steam or cookware absent from the photograph.
>
> Match the pot illustration's drawing technique. Use broken near-black charcoal contours with varied pressure, quick colored-pencil hatching and expressive blocks of coarse wax crayon. Sample the colors from the food photo. Let tiny flecks of cream paper show inside the forms. Use short opaque ivory strokes for highlights. Keep a clear silhouette and enough contrast to read as a small thumbnail on a dark background.
>
> Render one centered subject on a square canvas with a clear margin. Use true transparent alpha around the subject. Exclude captions, signatures, logos, handwritten words, decorative doodles, stars, hearts, sticker borders, background paper, photo panels and comparison layouts. Avoid smooth vector fills, airbrushed gradients and 3D rendering.

## Dish plates

[Transparent WebP plate assets](../../frontend/public/plates)

Built-in ImageGen drew the six empty plates in a three-column sheet. The prompt requested evenly spaced, overhead, textured ceramics with empty centers and a transparent background. The designs are terracotta dots, midnight blue speckles, green vines on ivory, cherries and tulips on blush clay, buttercream with ochre and sage speckles, and a cobalt-lined porcelain flower. The sheet was cropped into individual 480-pixel transparent assets for the editor and menu.

Built-in ImageGen drew four more plates in a two-by-two sheet. The prompt requested straight-down transparent cutouts of matte glazed stoneware with hand-painted details. The four designs are ivory porcelain with pale blue petals, ivory with large wine-red polka dots, ivory with dense navy radial stripes, and a scalloped orange blossom dish with olive accents. The individual WebP assets retain transparent backgrounds.

Built-in ImageGen drew the next 16 designs across three sheets of textured, empty dishes. The prompt specified overhead views for the indigo splatter, yellow wildflowers, amber glaze, gold gingham, red loop scallop, pink heart, fluted ivory, wood, beaded silver, pink blossom, handled stoneware, blue oval platter, red ribbons, blue scallops with an olive ring, blue checkerboard, and confetti scallop. The individual assets are 480-pixel transparent WebP cutouts ordered after the cobalt flower plate.
