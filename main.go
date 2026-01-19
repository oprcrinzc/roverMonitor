package main

import (
	"fmt"
	"image/color"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
	"go.bug.st/serial"
)

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.SetTargetFPS(144)
	rl.SetExitKey(rl.KeyNull)

	rl.InitWindow(800, 800, "Rover V -2.0")
	defer rl.CloseWindow()

	//	btn_seq.Add(NewBtn("test", 100, 100, 60, 20))

	fmt.Println(btn_seq)

	for !rl.WindowShouldClose() {
		btn_seq.Render()
		Update()
		GetPortsSerial()

		rl.BeginDrawing()
		rl.ClearBackground(rl.Blue)

		// rl.DrawRectangle(50, 200, 20, 20, rl.Orange)
		if len(Ports) > 0 {
			for i := range Ports {
				btn_seq.Add(*NewBtn(strconv.Itoa(i), 20+(int32(i)*40), 60, 20, 20).Bind(
					func() {
						SelectedPort = &i
					}))
			}
			if SelectedPort != nil {
				rl.DrawText(Ports[*SelectedPort], 20, 20, 20, rl.RayWhite)
				ReadSerial()

				/*if rl.GetGamepadAxisMovement(0, rl.GamepadAxisLeftX) > 0 {
					Port.Write([]byte{'A'})
					fmt.Println("GAMEPAD")
				}*/

				//	fmt.Println(IrSensor)
				for ir := range 8 {
					isActive := (IrSensor >> ir) & uint8(1)
					colLight := rl.Brown
					// fmt.Println(isActive)
					if isActive == 1 {
						colLight = rl.Red
					}
					rl.DrawRectangle(50+(int32(ir)*40), 150, 30, 30, colLight)
				}
			}
		} else {
			IsPortOpen = false
		}
		rl.EndDrawing()
	}
}

func Update() {
	MousePos = rl.GetMousePosition()
	if Hovers > 0 {
		rl.SetMouseCursor(rl.MouseCursorPointingHand)
	} else {
		rl.SetMouseCursor(rl.MouseCursorArrow)
	}
	Hovers = 0
	btn_seq = []Btn{}
}

var (
	Ports        []string
	SelectedPort *int = nil
	MousePos     rl.Vector2
	Hovers       int
	IsPortOpen   bool = false
	Port         serial.Port
	IrSensor     uint8
	btn_seq      BtnSeq = []Btn{}

// bufferEmpty  []byte = make([]byte, 100)
)

func GetPortsSerial() {
	ports, err := serial.GetPortsList()
	if err != nil {
		fmt.Println(err)
	}
	Ports = ports
}

func ReadSerial() {
	if !IsPortOpen {
		port, err := serial.Open(
			Ports[*SelectedPort],
			&serial.Mode{BaudRate: 115200},
		)
		if err != nil {
			fmt.Println(err)
			return
		} else {
			IsPortOpen = true
			Port = port
		}
	}
	buffer := make([]byte, 200)
	n, err := Port.Read(buffer)
	if err != nil {
		fmt.Println(err)
	}
	if n == 0 {
		return
	}
	dataIn := string(buffer[:n])
	//for t := range len(dataIn) {
	//	print(dataIn[t])
	//}
	readSeg := ""
	readBuff := ""
	for i, s := range dataIn {
		if readSeg != "" {
			if s == 44 || s == 10 {
				if readSeg == "IR" {
					g, err := strconv.Atoi(readBuff)
					if err != nil {
						readBuff = ""
						readSeg = ""

						return

						// fmt.Println(err)
					} else {
						IrSensor = uint8(g)
					}
					readBuff = ""
					readSeg = ""
				}
				continue
			}
			readBuff += string(s)

		} else {
			if i != 0 {
				if s == 82 && dataIn[i-1] == 73 {
					readSeg = "IR"
				}
			}
			readBuff = ""
		}
	}

	// fmt.Print(len(string(dataIn)), string(dataIn), "\n\n\n")
	//
	// ASCII
	// 0   = 7382 48 10
	// 8   = 7382 56 10
	// 16  = 7382 4954 10
	// 32  = 7382 5150 10
	// 64  = 7382 5452 10
	// 128 = 7382 495056 10
}

type (
	Btn struct {
		Label  string
		X      int32
		Y      int32
		Width  int32
		Height int32
		fun    func()
		Col    color.RGBA
	}
	BtnSeq []Btn
)

func (bq *BtnSeq) Add(b Btn) *BtnSeq {
	// (*bq)[len(*bq)] = b
	*bq = append(*bq, b)
	return bq
}

func (bq BtnSeq) Render() {
	if len(bq) > 0 {
		for i := range len(bq) {
			fontSize := int32(20)
			bq[i].Update()
			rl.DrawRectangle(bq[i].X, bq[i].Y, bq[i].Width, bq[i].Height, bq[i].Col)
			mt := rl.MeasureText(bq[i].Label, fontSize)
			rl.DrawText(bq[i].Label, bq[i].X+bq[i].Width/2-mt/2, bq[i].Y+bq[i].Height/2-fontSize/2, fontSize, rl.RayWhite)
		}
	}
}

func (btn *Btn) Update() {
	tX := MousePos.X >= float32(btn.X) && MousePos.X <= float32(btn.X+btn.Width)
	tY := MousePos.Y >= float32(btn.Y) && MousePos.Y <= float32(btn.Y+btn.Height)
	if tX && tY {
		btn.Col = rl.Red
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			btn.fun()
		}
		Hovers += 1
	} else {
		btn.Col = rl.Orange
	}
}

func (btn *Btn) Bind(f func()) *Btn {
	btn.fun = f
	return btn
}

func NewBtn(label string, x, y, w, h int32) *Btn {
	return &Btn{
		Label:  label,
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
		Col:    rl.Orange,
	}
}
