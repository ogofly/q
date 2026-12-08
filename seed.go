package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"q/internal/auth"
	"q/internal/store"
)

func seedDemo(args []string) error {
	flags := flag.NewFlagSet("seed-demo", flag.ContinueOnError)
	data := flags.String("data", "./data", "数据目录")
	password := flags.String("password", "q-demo-2026", "演示账号密码（至少 8 位）")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if len(*password) < 8 {
		return errors.New("密码至少 8 个字符")
	}
	st, err := store.Open(*data)
	if err != nil {
		return err
	}
	defer st.Close()
	ctx := context.Background()

	existing, err := st.ListUsers(ctx)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return errors.New("数据库已有账号；演示数据只能在空库生成，请换一个 -data 目录")
	}

	hash, err := auth.HashPassword(*password)
	if err != nil {
		return err
	}
	people := []struct{ username, name, role string }{
		{"liumin", "刘敏", "销售"},
		{"wangming", "王明", "仓库"},
		{"zhanggong", "张工", "技术"},
		{"chenxiao", "陈晓", "发货"},
	}
	ids := map[string]string{}
	for _, p := range people {
		u, err := st.CreateUser(ctx, p.username, p.name, p.role, hash)
		if err != nil {
			return err
		}
		ids[p.username] = u.ID
	}

	categories := []store.Category{
		{Name: "设备调试", Kind: "case", Common: true,
			DefaultFields: []store.Field{{Key: "客户"}, {Key: "联系人"}, {Key: "调试需求"}},
			RecordTypes:   []string{"客户寄出", "收货", "调试", "打包", "发货", "客户反馈"}},
		{Name: "路灯控制器", Kind: "item", Common: true,
			DefaultFields: []store.Field{{Key: "SN"}, {Key: "IMEI"}, {Key: "型号"}},
			RecordTypes:   []string{"收货", "调试", "打包", "发货"}},
		{Name: "包裹", Kind: "item", RecordTypes: []string{"打包", "发货"},
			DefaultFields: []store.Field{{Key: "物流公司"}, {Key: "寄出单号"}}},
		{Name: "采购", Kind: "case", RecordTypes: []string{"下单", "收货"}},
		{Name: "维修", Kind: "case", RecordTypes: []string{"收货", "维修", "发货"}},
	}
	for _, c := range categories {
		if _, err := st.SaveCategory(ctx, c); err != nil {
			return err
		}
	}

	if err := st.SetCounter(ctx, "object:C", 128); err != nil {
		return err
	}
	if err := st.SetCounter(ctx, "object:I", 101); err != nil {
		return err
	}
	tagIDs, err := st.NextTagIDs(ctx, 12)
	if err != nil {
		return err
	}

	case1, err := st.CreateObject(ctx, store.ObjectInput{
		Kind: "case", Category: "设备调试", Name: "华兴科技 · 设备调试", UserID: ids["liumin"],
		KV: []store.KV{
			{Key: "客户", Value: "华兴科技"},
			{Key: "联系人", Value: "王先生"},
			{Key: "联系电话", Value: "13800001234"},
			{Key: "设备类型", Value: "路灯控制器"},
			{Key: "调试需求", Value: "排查设备无法联网问题"},
			{Key: "寄入单号", Value: "SF1234567890", Color: "#BFDBFE"},
			{Key: "寄回地址", Value: "上海市示例路 88 号"},
		},
	})
	if err != nil {
		return err
	}
	case2, err := st.CreateObject(ctx, store.ObjectInput{
		Kind: "case", Category: "设备调试", Name: "远山科技 · 样品调试", UserID: ids["liumin"],
		KV: []store.KV{
			{Key: "客户", Value: "远山科技"},
			{Key: "调试需求", Value: "验证新固件连接稳定性"},
			{Key: "寄回地址", Value: "杭州市示例路 16 号"},
			{Key: "寄入单号", Value: "SF2222222222"},
		},
	})
	if err != nil {
		return err
	}
	item, err := st.CreateObject(ctx, store.ObjectInput{
		Kind: "item", Category: "路灯控制器", Name: "远山科技 · 路灯控制器", TagID: tagIDs[0], UserID: ids["wangming"],
		KV: []store.KV{
			{Key: "SN", Value: "LC20260020"},
			{Key: "IMEI", Value: "860012345678900"},
			{Key: "型号", Value: "LC-01"},
		},
	})
	if err != nil {
		return err
	}
	item, err = st.UpdateObject(ctx, item.ID, ids["wangming"], store.ObjectPatch{KV: &[]store.KV{
		{Key: "SN", Value: "LC20260020"},
		{Key: "IMEI", Value: "860012345678900"},
		{Key: "型号", Value: "LC-01"},
	}})
	if err != nil {
		return err
	}

	if _, err := st.CreateRecord(ctx, store.RecordInput{
		Title: "客户寄出", ObjectIDs: []string{case1.ID},
		KV:     []store.KV{{Key: "寄入单号", Value: "SF1234567890"}},
		UserID: ids["liumin"],
	}); err != nil {
		return err
	}
	if _, err := st.CreateRecord(ctx, store.RecordInput{
		Title: "收货", ObjectIDs: []string{case2.ID, item.ID},
		KV: []store.KV{
			{Key: "存放位置", Value: "待调试区 A2"},
			{Key: "随附物品", Value: "电源适配器 × 1"},
			{Key: "外观", Value: "正常", Color: "#BBF7D0"},
		},
		UserID: ids["wangming"],
	}); err != nil {
		return err
	}

	if _, err := st.CreateTodo(ctx, ids["liumin"], store.TodoInput{
		Text: "收到客户设备后确认并贴标签", To: ids["wangming"],
		ObjectIDs: []string{case1.ID}, TargetObjectID: case1.ID,
	}); err != nil {
		return err
	}
	if _, err := st.CreateTodo(ctx, ids["wangming"], store.TodoInput{
		Text: "验证新固件连接稳定性", To: ids["zhanggong"], Action: "调试",
		ObjectIDs: []string{case2.ID, item.ID}, TargetObjectID: item.ID,
	}); err != nil {
		return err
	}

	customer := []store.Field{{Key: "客户"}, {Key: "联系人"}, {Key: "联系电话"}, {Key: "设备类型"}, {Key: "调试需求"}, {Key: "寄入单号"}, {Key: "寄回地址"}}
	if _, err := st.SaveTemplate(ctx, store.NewObjectScope("case", "设备调试"), &customer, nil); err != nil {
		return err
	}
	debugCommon := []store.Field{{Key: "故障原因"}, {Key: "处理方式"}, {Key: "原固件版本"}, {Key: "当前固件版本"}, {Key: "测试结果", Color: "#BBF7D0"}}
	if _, err := st.SaveTemplate(ctx, store.RecordScope("item", "路灯控制器", "调试"), &debugCommon, nil); err != nil {
		return err
	}
	if _, err := st.SaveTemplate(ctx, store.RecordScope("item", "包裹", "发货"), &[]store.Field{{Key: "物流公司"}, {Key: "寄出单号"}, {Key: "收件地址"}}, nil); err != nil {
		return err
	}

	fmt.Printf("演示数据已生成：%s %s %s\n", case1.ID, case2.ID, item.ID)
	fmt.Println("账号（密码相同）：")
	for _, p := range people {
		fmt.Printf("  %s  %s  %s\n", p.username, p.name, p.role)
	}
	fmt.Printf("  密码: %s\n", *password)
	return nil
}
