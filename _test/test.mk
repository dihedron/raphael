_R := dist/raphael_linux_amd64_v1/raphael
_O := dist/raphael_linux_amd64_v1

.PHONY: test-draw-canvas
test-draw-canvas: compile # create canvases of a colour and of a gradient
	@$(_R) draw canvas --size=640,480 --fill=#FF0000 --output=$(_O)/red.png
	@$(_R) draw canvas --size=640,480 --fill=#00FF00 --output=$(_O)/green.jpg
	@$(_R) draw canvas --size=640,480 --fill="radial 50%,50% 50% #FFFFFF@0 #0000FF@1" --output=$(_O)/radial.bmp

.PHONY: test-draw-rectangle
test-draw-rectangle: compile # draw filled, stroked, rounded and rotated rectangles
	@$(_R) draw rectangle --input=_test/test.jpg --point=650,100 --size=150,125 --fill=#FF0000 --output=$(_O)/filled.png
	@$(_R) draw rectangle --input=_test/test.jpg --point=650,200 --size=150,125 --fill=none --stroke=#00FF00 --stroke-width=10 --output=$(_O)/stroked.png
	@$(_R) draw rectangle --input=_test/test.jpg --point=650,400 --size=150,125 --fill=#FFFFFF --corner=15 --rotate=30 --output=$(_O)/rounded-rotated.png

.PHONY: test-draw-circle
test-draw-circle: compile # draw a circle
	@$(_R) draw circle --input=_test/test.jpg --point=650,200 --radius=50 --fill=#FF000080 --stroke=#FFFFFF --stroke-width=4 --output=$(_O)/circle.png

.PHONY: test-draw-ellipse
test-draw-ellipse: compile # draw an ellipse
	@$(_R) draw ellipse --input=_test/test.jpg --point=650,200 --radius=100,50 --fill=#00FF00 --output=$(_O)/ellipse.png

.PHONY: test-draw-arc
test-draw-arc: compile # draw arcs of a circle and of an ellipse
	@$(_R) draw arc --input=_test/test.jpg --point=650,200 --radius=100 --range=0,270 --stroke=#FF0000 --stroke-width=10 --output=$(_O)/arc-circle.png
	@$(_R) draw arc --input=_test/test.jpg --point=650,200 --radius=100,50 --range=0,270 --stroke=#00FF00 --stroke-width=6 --dash=12,6 --output=$(_O)/arc-ellipse.png

.PHONY: test-draw-text
test-draw-text: compile # write text with a font file and with a built-in font
	@$(_R) draw text --point=650,100 --font-size=72 --font=_test/Economica/Economica-Regular.ttf --fill=#FFFFFF --input=_test/test.jpg --output=$(_O)/text.png --text="HALLO, WORLD!"
	@$(_R) draw text --point=50%,95% --anchor=bottom --font-size=48 --font=go-bold --fill="linear 0,0 100%,0 #FF8800@0 #8800FF@1" --input=_test/test.jpg --output=$(_O)/text-gradient.png --text="gradient"

.PHONY: test-draw-image
test-draw-image: compile # draw an image on an image
	@$(_R) draw image --point=650,100 --input=_test/test.jpg --output=$(_O)/image.jpg --path=_test/apple.png

.PHONY: test-draw-pipeline
test-draw-pipeline: compile # chain commands in a pipe
	@cat _test/test.jpg | \
	$(_R) draw image --point=460,25 --path=_test/apple.png --format=jpeg | \
	$(_R) draw text --point=600,100 --font-size=72 --font=_test/Economica/Economica-Regular.ttf --fill=#FFFFFF --format=jpeg --text="HALLO, WORLD..." | \
	$(_R) draw text --point=700,160 --font-size=48 --font=_test/Economica/Economica-Regular.ttf --fill=#00FF0033 --output=$(_O)/pipeline.jpg --text="... from me!"

.PHONY: test-show
test-show: compile # show the size of an image and the colour of a pixel
	@$(_R) show size --input=_test/test.jpg
	@$(_R) show pixel --point=100,100 --input=_test/test.jpg

.PHONY: test-crop
test-crop: compile # crop an image
	@$(_R) crop rectangle --input=_test/test.jpg --point=100,100 --size=300,200 --output=$(_O)/cropped.png

.PHONY: test-rotate
test-rotate: compile # rotate an image, in its canvas and with the canvas grown
	@$(_R) rotate image --input=_test/test.jpg --angle=45 --pivot=10,10 --output=$(_O)/rotated.png
	@$(_R) rotate image --input=_test/test.jpg --angle=45 --resize --output=$(_O)/rotated-resized.png

.PHONY: test-flip
test-flip: compile # flip an image
	@$(_R) flip image --input=_test/test.jpg --axis=horizontal --output=$(_O)/flipped-h.png
	@$(_R) flip image --input=_test/test.jpg --axis=vertical --output=$(_O)/flipped-v.png

.PHONY: test-scale
test-scale: compile # scale an image
	@$(_R) scale image --input=_test/test.jpg --factor=0.5 --output=$(_O)/half.png
	@$(_R) scale image --input=_test/test.jpg --size=300,0 --output=$(_O)/300-wide.png

.PHONY: test-run
test-run: compile # run the example Drawfile
	@$(_R) run _test/Drawfile --arg out=../$(_O)/card.png --allow-paths=$(_O)
