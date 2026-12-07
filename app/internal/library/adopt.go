package library

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"skillmanager/locales"
)

// ——— 收进 Skill 库 ———

// adoptSource 是技能放在某个 Agent 自己目录里的那份真实目录：只有一份、
// 不在技能库、别的地方都是指向它的单个链接时才有。没有时 ok 为假。
//
// 不收的：整组链接里的（它要的是原地的真实子目录，换成链接就读不到了）、
// 整个技能目录链接过来的（两处其实是同一项，处理一处会连带另一处）、应用
// 按「指定的 Agent」装进来的（记录按原位置追踪更新，搬走就断了）。
func (l *Library) adoptSource(s *Skill) (p place, ok bool) {
	if s == nil || s.Source != Mine || s.Shared || s.Copies > 0 || s.LinkedFrom() == 0 {
		return p, false
	}
	i := slices.IndexFunc(s.places, func(p place) bool {
		return !p.link && !p.nested && p.real == s.Real && p.dir != l.Root && l.dirOwner(p.dir) != ""
	})
	if i < 0 {
		return p, false
	}
	src := s.places[i]
	for j, o := range slices.Concat(s.places, s.elsewhere) {
		if j != i && (!o.link || o.nested) {
			return p, false
		}
	}
	if !l.disk {
		return src, true
	}
	for _, place := range []string{src.path, src.real} {
		if _, imported := l.ImportedFrom(place); imported {
			return p, false
		}
	}
	return src, true
}

// CanAdopt 报告技能可以收进技能库：只有一份，放在某个 Agent 自己的目录
// 里，别的 Agent 靠链接读到它，技能库里也没有同名的一项。
func (l *Library) CanAdopt(s *Skill) bool {
	if _, ok := l.adoptSource(s); !ok {
		return false
	}
	if !l.disk {
		return true
	}
	_, err := os.Lstat(filepath.Join(l.Root, s.Name))
	return errors.Is(err, os.ErrNotExist)
}

// AdoptOwner 是技能现在放在谁的目录里，CanAdopt 为假时为空。
func (l *Library) AdoptOwner(s *Skill) string {
	p, ok := l.adoptSource(s)
	if !ok {
		return ""
	}
	return l.dirOwner(p.dir)
}

// AdoptPlan 是收进技能库时装了的 Agent 那边怎么变（确认框用）：linked 的
// 不读技能库，改成指向技能库的链接（含经没有主人的目录读到的）；dropped
// 的读技能库，自己目录里那一项删掉。按 Catalog 的顺序。
func (l *Library) AdoptPlan(s *Skill) (linked, dropped []string) {
	if _, ok := l.adoptSource(s); !ok {
		return nil, nil
	}
	add := func(out *[]string, ids ...string) {
		for _, id := range ids {
			if id != "" && !slices.Contains(*out, id) {
				*out = append(*out, id)
			}
		}
	}
	for _, p := range s.places {
		c := l.copyOf(p)
		switch l.mergeStep(c, "") {
		case stepLink:
			add(&linked, c.Owner)
		case stepTrash:
			add(&dropped, c.Owner)
		case stepKeep:
			add(&linked, c.Readers...)
		}
	}
	byCatalog := func(a, b string) int { return catalogIndex(l.custom, a) - catalogIndex(l.custom, b) }
	slices.SortFunc(linked, byCatalog)
	slices.SortFunc(dropped, byCatalog)
	return linked, dropped
}

// Adopt 把放在某个 Agent 目录里的技能移进技能库：先复制一份进技能库，
// 再按收成一份的规矩处理原来各处（主人不读技能库的换成指向技能库的链接，
// 读的删掉，原来那份移到废纸篓）；没有主人的目录和没装的 Agent 目录里的
// 链接改指向技能库。Codex、ZCode 按路径记停用，停用的跟着搬到新路径。
// 调用方随后重新扫描。
func (l *Library) Adopt(s *Skill) (_ MergeResult, err error) {
	defer l.track("tidy", "adopt", s.Name)(&err)
	var r MergeResult
	release, err := lockSkill(s.Name)
	if err != nil {
		return r, err
	}
	defer release()
	if !l.CanAdopt(s) {
		return r, errors.New(locales.CopiesNothingToMerge())
	}

	if !l.disk {
		for _, p := range s.places {
			switch c := l.copyOf(p); l.mergeStep(c, "") {
			case stepLink, stepKeep:
				r.Linked++
			case stepTrash:
				r.count(c)
			}
		}
		s.Shared, s.Real = true, filepath.Join(l.Root, s.Name)
		return r, nil
	}

	// 按路径记停用的 Agent：直接看配置，不看界面状态（总开关关着时界面上
	// 全是停用，但不该替它写单独的停用项）
	var disabled []string
	for _, id := range s.Available {
		if !pathKeyed(id) {
			continue
		}
		name, path := s.nativeTarget(id)
		if on, err := l.readAgentConfig(id).allowed(id, name, path); err == nil && !on {
			disabled = append(disabled, id)
		}
	}

	lib := filepath.Join(l.Root, s.Name)
	if err := os.MkdirAll(l.Root, 0o755); err != nil {
		return r, err
	}
	// 先复制到同目录的临时位置再改名：中途失败不会在技能库里留下半份
	tmp, err := os.MkdirTemp(l.Root, ".adopt-*")
	if err != nil {
		return r, err
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, s.Name)
	if err := copyDir(s.Real, staged); err != nil {
		return r, err
	}
	if _, err := os.Lstat(lib); err == nil {
		return r, errors.New(locales.CollectNameExists(s.Name))
	}
	if err := os.Rename(staged, lib); err != nil {
		return r, err
	}
	shared := lib
	if real, err := realPath(lib); err == nil {
		shared = real
	}

	var errs []error
	// 停用项趁旧位置还是真实目录时搬：旧位置换成链接后，配置里的旧路径会
	// 解析到新位置，看起来像已经停用，新路径就写不进去了
	oldMD, newMD := filepath.Join(s.Real, "SKILL.md"), filepath.Join(shared, "SKILL.md")
	for _, id := range disabled {
		s.targets[id] = newMD
		if err := l.setNative(s, id, false); err != nil {
			errs = append(errs, err)
			continue
		}
		// 清掉旧路径上这里写的停用项；用户自己写的会报错，留着不动
		s.targets[id] = oldMD
		_ = l.setNative(s, id, true)
		s.targets[id] = newMD
	}

	for _, p := range s.places {
		c := l.copyOf(p)
		// 原来的各处都指向（或就是）旧位置，按扫描时的样子算：不能看现在
		// 解析到哪，旧位置换成链接后，经它转一道的也会解析到技能库
		switch l.mergeStep(c, shared) {
		case stepKeep:
			if err := repoint(c.Path, shared); err != nil {
				errs = append(errs, err)
				continue
			}
			r.Linked++
		case stepTrash:
			if err := l.remove(c); err != nil {
				errs = append(errs, err)
				continue
			}
			r.count(c)
		case stepLink:
			if c.Link {
				if err := repoint(c.Path, shared); err != nil {
					errs = append(errs, err)
					continue
				}
			} else {
				if err := l.remove(c); err != nil {
					errs = append(errs, err)
					continue
				}
				from := c.Dir
				if real, err := realPath(c.Dir); err == nil {
					from = real
				}
				target, err := filepath.Rel(from, shared)
				if err != nil {
					target = shared
				}
				if err := makeLink(target, c.Path); err != nil {
					errs = append(errs, err)
					continue
				}
			}
			r.Linked++
		}
	}
	// 没装的 Agent 目录、早年的目录里的链接：改指向技能库，不然原来那份
	// 移走后就断了
	for _, p := range s.elsewhere {
		if err := repoint(p.path, shared); err != nil {
			errs = append(errs, err)
			continue
		}
		r.Linked++
	}

	// 「添加到 Agent」建的链接记着指向哪：跟着改，不然「移除」就不认了
	l.loadNativeData()
	if l.nativeErr == nil {
		changed := false
		for path, target := range l.nativeData.Links {
			if !samePlace(target, s.Real) {
				continue
			}
			if isLink(path) {
				l.nativeData.Links[path] = shared
			} else {
				delete(l.nativeData.Links, path)
			}
			changed = true
		}
		if changed {
			errs = append(errs, l.saveNativeData())
		}
	}
	return r, errors.Join(errs...)
}
