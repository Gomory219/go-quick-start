package main

import "fmt"

// 练习4：组合模式

// 题目描述：
// 使用组合模式实现一个"电动车"结构体。
// 要求：
// 1. 定义 Vehicle 结构体（Brand string, Speed int）
// 2. Vehicle 有方法 Start() 和 Stop()
// 3. 定义 ElectricEngine 结构体（BatteryLevel int）
// 4. ElectricEngine 有方法 Charge() 和 GetBatteryLevel() int
// 5. 定义 ElectricCar 结构体，组合 Vehicle 和 ElectricEngine
// 6. ElectricCar 重写 Start() 方法，启动前检查电池电量

// TODO: 定义 Vehicle 结构体
type Vehicle struct {
	// 在这里定义字段
	Brand string
	Speed int
}

// TODO: 实现 Vehicle 的方法
func (v Vehicle) Start() {
	// 在这里实现
	v.Speed = 100
	fmt.Printf("%s车启动了 速度是%d\n", v.Brand, v.Speed)
}

func (v Vehicle) Stop() {
	// 在这里实现
	v.Speed = 0
	fmt.Printf("%s车启动了 速度是%d\n", v.Brand, v.Speed)
}

// TODO: 定义 ElectricEngine 结构体
type ElectricEngine struct {
	// 在这里定义字段
	BatteryLevel int
}

// TODO: 实现 ElectricEngine 的方法
func (e *ElectricEngine) Charge() {
	// 在这里实现（增加电池电量）
	e.BatteryLevel = 100
	fmt.Println("充电了")
}

func (e ElectricEngine) GetBatteryLevel() int {
	// 在这里实现
	return e.BatteryLevel
}

// TODO: 定义 ElectricCar 结构体（组合 Vehicle 和 ElectricEngine）
type ElectricCar struct {
	// 在这里组合 Vehicle 和 ElectricEngine
	Vehicle
	ElectricEngine
}

// TODO: 重写 Start 方法
// 提示：如果电池电量 < 20，打印"电量不足，无法启动"，否则调用 Vehicle.Start()
func (ec ElectricCar) Start() {
	// 在这里实现
	if ec.BatteryLevel < 20 {
		fmt.Printf("电量不足，无法启动")
	}
	ec.Vehicle.Start()
}

func main() {
	fmt.Println("=== 练习4：组合模式 ===")

	car := ElectricCar{
		Vehicle:        Vehicle{Brand: "Tesla", Speed: 0},
		ElectricEngine: ElectricEngine{BatteryLevel: 15},
	}

	fmt.Printf("电池电量: %d%%\n", car.GetBatteryLevel())
	car.Start() // 应该提示电量不足

	car.Charge()
	car.Charge()
	fmt.Printf("充电后电量: %d%%\n", car.GetBatteryLevel())
	car.Start() // 应该可以启动
}
