(() => {
  'use strict';

  const root = document.documentElement;
  const langButton = document.getElementById('lang-switch');
  const copyStatus = document.getElementById('copy-status');
  const storageKey = 'oar-site-language';
  const originalHTML = new WeakMap();

  function initialLanguage() {
    const saved = localStorage.getItem(storageKey);
    if (saved === 'zh' || saved === 'en') return saved;
    return (navigator.language || '').toLowerCase().startsWith('zh') ? 'zh' : 'en';
  }

  function formatInline(text) {
    const escaped = text
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;');
    return escaped
      .replace(/&lt;br&gt;/g, '<br>')
      .replace(/`([^`]+)`/g, '<code>$1</code>');
  }

  function applyLanguage(language) {
    root.lang = language === 'zh' ? 'zh-CN' : 'en';
    if (langButton) {
      langButton.textContent = language === 'zh' ? 'EN' : '中';
      langButton.setAttribute('aria-label', language === 'zh' ? 'Switch to English' : '切换到中文');
    }
    document.querySelectorAll('[data-en]').forEach((element) => {
      if (!originalHTML.has(element)) originalHTML.set(element, element.innerHTML);
      const english = element.getAttribute('data-en');
      element.innerHTML = language === 'en' ? formatInline(english) : originalHTML.get(element);
    });
    document.querySelectorAll('[data-en-aria]').forEach((element) => {
      if (!element.dataset.zhAria) element.dataset.zhAria = element.getAttribute('aria-label') || '';
      element.setAttribute('aria-label', language === 'en' ? element.dataset.enAria : element.dataset.zhAria);
    });
    const isDocs = location.pathname.endsWith('docs.html') || document.body.dataset.page === 'docs';
    if (language === 'en') {
      document.title = isDocs ? 'Documentation — OpenAgentRule' : 'OpenAgentRule — One rule system for every agent and domain';
      const description = document.querySelector('meta[name="description"]');
      if (description) description.content = 'A Go single-binary spec workflow with domain packs, divide-and-conquer planning, multimodal evidence, parallel agent leases and ten agent entry files.';
    } else {
      document.title = isDocs ? '文档 — OpenAgentRule' : 'OpenAgentRule — 让 Agent 团队遵守同一套规则';
      const description = document.querySelector('meta[name="description"]');
      if (description) description.content = 'Go 单文件规范驱动工具：通用领域包、分而治之、多模态证据、并行 Agent 与全 Agent 入口一致性。';
    }
    localStorage.setItem(storageKey, language);
    document.dispatchEvent(new CustomEvent('oar:languagechange', { detail: language }));
  }

  langButton?.addEventListener('click', () => {
    applyLanguage(root.lang.startsWith('zh') ? 'en' : 'zh');
  });

  // Mobile navigation
  const menuButton = document.getElementById('menu-toggle');
  const mobileMenu = document.getElementById('mobile-menu');
  function closeMenu() {
    if (!menuButton || !mobileMenu) return;
    menuButton.setAttribute('aria-expanded', 'false');
    menuButton.setAttribute('aria-label', root.lang.startsWith('zh') ? '打开菜单' : 'Open menu');
    mobileMenu.hidden = true;
    document.body.classList.remove('nav-open');
  }
  menuButton?.addEventListener('click', () => {
    const open = menuButton.getAttribute('aria-expanded') === 'true';
    menuButton.setAttribute('aria-expanded', String(!open));
    menuButton.setAttribute('aria-label', open ? '打开菜单' : '关闭菜单');
    mobileMenu.hidden = open;
    document.body.classList.toggle('nav-open', !open);
  });
  mobileMenu?.querySelectorAll('a').forEach((link) => link.addEventListener('click', closeMenu));
  window.addEventListener('resize', () => { if (window.innerWidth > 860) closeMenu(); });

  // Header and reveal motion
  const header = document.getElementById('site-header');
  const updateHeader = () => header?.classList.toggle('scrolled', window.scrollY > 12);
  updateHeader();
  window.addEventListener('scroll', updateHeader, { passive: true });
  const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const revealElements = document.querySelectorAll('.reveal');
  if (reducedMotion || !('IntersectionObserver' in window)) {
    revealElements.forEach((element) => element.classList.add('visible'));
  } else {
    const observer = new IntersectionObserver((entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          entry.target.classList.add('visible');
          observer.unobserve(entry.target);
        }
      });
    }, { threshold: 0.12, rootMargin: '0px 0px -30px' });
    revealElements.forEach((element) => observer.observe(element));
  }

  // Copy controls, including file:// where navigator.clipboard may be unavailable.
  async function copyText(text) {
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(text);
      } else {
        const area = document.createElement('textarea');
        area.value = text;
        area.setAttribute('readonly', '');
        area.style.position = 'fixed';
        area.style.opacity = '0';
        document.body.appendChild(area);
        area.select();
        const copied = document.execCommand('copy');
        area.remove();
        if (!copied) throw new Error('copy failed');
      }
      if (copyStatus) copyStatus.textContent = root.lang.startsWith('zh') ? '已复制到剪贴板' : 'Copied to clipboard';
    } catch {
      if (copyStatus) copyStatus.textContent = root.lang.startsWith('zh') ? '复制失败，请手动选择命令' : 'Copy failed; select the command manually';
    }
  }
  document.addEventListener('click', (event) => {
    const button = event.target.closest('[data-copy-target], [data-copy-text]');
    if (!button) return;
    if (button.hasAttribute('data-copy-text')) {
      copyText(button.getAttribute('data-copy-text'));
      return;
    }
    const target = document.getElementById(button.getAttribute('data-copy-target'));
    if (target) copyText(target.innerText.trim());
  });

  // Interactive command deck
  const commands = {
    propose: {
      cmd: 'oar propose hit-feedback --capability combat --stream combat --depends-on core-spec --scope "src/combat/feedback/**" --visual',
      output: {
        zh: ['Created agent-rule/变更/hit-feedback', '  proposal.md · design.md · tasks.md', '  specs/combat/spec.md · evidence.json', 'Domain: generic', 'Stream: combat', 'Depends on: core-spec', 'Scope: src/combat/feedback/**', '', '下一步：完成需求与任务，再运行 graph / validate'],
        en: ['Created agent-rule/changes/hit-feedback', '  proposal.md · design.md · tasks.md', '  specs/combat/spec.md · evidence.json', 'Domain: generic', 'Stream: combat', 'Depends on: core-spec', 'Scope: src/combat/feedback/**', '', 'Next: refine requirements, then run graph / validate']
      },
      description: {
        zh: '生成提案、设计、任务、能力增量与 change.json，并写入工作流、依赖和文件边界。模板本身不等于已经澄清的需求。',
        en: 'Scaffold proposal, design, tasks, capability delta and change.json with stream, dependency and scope metadata. Templates are not clarified requirements.'
      }
    },
    graph: {
      cmd: 'oar graph --strict',
      output: {
        zh: ['[combat]', '  core-spec      combat  tasks=5/5', '      scope: src/core/**', '  hit-feedback   combat  tasks=0/7 blocked-by=core-spec', '      scope: src/combat/feedback/**', '', '✓ 无边界冲突，无依赖环'],
        en: ['[combat]', '  core-spec      combat  tasks=5/5', '      scope: src/core/**', '  hit-feedback   combat  tasks=0/7 blocked-by=core-spec', '      scope: src/combat/feedback/**', '', '✓ No scope conflicts, no dependency cycles']
      },
      description: {
        zh: '按工作流展示活动变更、任务进度、依赖阻塞与文件边界。--strict 在边界冲突或依赖问题时以非零状态退出，适合 CI。此处为输出示意。',
        en: 'Group active changes by workstream and show progress, blocked-by dependencies and scope. --strict exits nonzero on conflicts or dependency problems for CI. Illustrative output only.'
      }
    },
    validate: {
      cmd: 'oar validate add-combat',
      output: {
        zh: ['✓ proposal / design / tasks', '✓ 7 个任务已完成', '✓ combat：2 个需求，3 个场景', '✓ 依赖 core-spec 已归档', '✓ screenshot ev-001 · SHA-256', '✓ log ev-002 · SHA-256', '', 'add-combat 有效，可以归档'],
        en: ['✓ proposal / design / tasks', '✓ 7 tasks complete', '✓ combat: 2 requirements, 3 scenarios', '✓ dependency core-spec archived', '✓ screenshot ev-001 · SHA-256', '✓ log ev-002 · SHA-256', '', 'add-combat is valid and ready to archive']
      },
      description: {
        zh: '校验必需文件、任务、需求场景、MODIFIED/REMOVED 目标、依赖存在性与依赖环、领域证据类型和哈希。此处是通过后的输出示例，不是真实执行记录。',
        en: 'Validate required files, tasks, scenarios, MODIFIED/REMOVED targets, dependencies and cycles, domain evidence kinds and hashes. This is illustrative success output, not a recorded run.'
      }
    },
    archive: {
      cmd: 'oar archive add-combat --agent team-lead',
      output: {
        zh: ['Merged ADDED / MODIFIED / REMOVED → specs/combat/spec.md', 'Moved → agent-rule/归档/2026-12-07-add-combat', 'History → history.jsonl', '', '✓ 变更已归档，主规范已更新'],
        en: ['Merged ADDED / MODIFIED / REMOVED → specs/combat/spec.md', 'Moved → agent-rule/archive/2026-12-07-add-combat', 'History → history.jsonl', '', '✓ Change archived; main spec updated']
      },
      description: {
        zh: '只有全部任务完成且校验通过才会归档。归档按需求名称合并增量，再移动整个变更目录并追加历史；合并结果仍应经过代码评审。',
        en: 'Archive requires all tasks complete and validation to pass. Named requirement deltas are merged before the directory moves and history is appended. Review merges during code review.'
      }
    }
  };
  const commandOutput = document.getElementById('command-output');
  const commandDescription = document.getElementById('command-description');
  const commandLabel = document.getElementById('command-label');
  const commandPanel = document.getElementById('command-panel');
  const tabs = [...document.querySelectorAll('[data-command]')];
  let activeCommand = 'propose';
  function renderCommand() {
    if (!commandOutput) return;
    const language = root.lang.startsWith('zh') ? 'zh' : 'en';
    const data = commands[activeCommand];
    const lines = data.output[language];
    const escaped = (value) => value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
    commandOutput.innerHTML = `<span class="t-cmd">$ ${escaped(data.cmd)}</span>\n` + lines.map((line) => {
      const cls = line.startsWith('✓') || line.startsWith('Merged') ? 't-ok' : line.startsWith('下一步') || line.startsWith('Next') ? 't-dim' : '';
      return `<span class="${cls}">${escaped(line)}</span>`;
    }).join('\n');
    if (commandDescription) {
      commandDescription.textContent = data.description[language];
      commandDescription.removeAttribute('data-en');
    }
    if (commandLabel) commandLabel.textContent = `TERMINAL / ${activeCommand.toUpperCase()}`;
    const copyButton = document.querySelector('[data-copy-target="command-output"]');
    if (copyButton) copyButton.setAttribute('data-copy-text', data.cmd);
  }
  tabs.forEach((tab) => {
    tab.addEventListener('click', () => {
      activeCommand = tab.dataset.command;
      tabs.forEach((item) => {
        const selected = item === tab;
        item.setAttribute('aria-selected', String(selected));
        item.tabIndex = selected ? 0 : -1;
      });
      if (commandPanel) commandPanel.setAttribute('aria-labelledby', tab.id);
      renderCommand();
    });
    tab.addEventListener('keydown', (event) => {
      const index = tabs.indexOf(tab);
      if (!['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(event.key)) return;
      event.preventDefault();
      const next = (index + 1 + (['ArrowLeft', 'ArrowUp'].includes(event.key) ? -1 : 1) + tabs.length) % tabs.length;
      tabs[next].focus();
      tabs[next].click();
    });
  });

  // Localized directory mapping preview
  const mappings = {
    'zh-CN': { specs: '规范', changes: '变更', archive: '归档' },
    en: { specs: 'specs', changes: 'changes', archive: 'archive' },
    'zh-TW': { specs: '規範', changes: '變更', archive: '封存' },
    ja: { specs: '仕様', changes: '変更', archive: 'アーカイブ' },
    ko: { specs: '사양', changes: '변경', archive: '보관' }
  };
  const languagePreview = document.getElementById('language-preview');
  function renderLanguage(value) {
    if (!languagePreview) return;
    const mapping = mappings[value];
    languagePreview.innerHTML = `<span class="comment">// logical keys stay stable</span>\n{\n  <span class="file">"language"</span>: "${value}",\n  <span class="file">"profile"</span>: "unity",\n  <span class="file">"dirs"</span>: {\n    "specs":   <span class="folder">"${mapping.specs}"</span>,\n    "changes": <span class="folder">"${mapping.changes}"</span>,\n    "archive": <span class="folder">"${mapping.archive}"</span>\n  }\n}\n\n<span class="comment"># agents resolve paths through project.json</span>`;
  }
  document.querySelectorAll('[data-language]').forEach((button) => {
    button.addEventListener('click', () => {
      document.querySelectorAll('[data-language]').forEach((item) => item.setAttribute('aria-pressed', String(item === button)));
      renderLanguage(button.dataset.language);
    });
  });

  // Docs mobile table of contents and scroll spy
  const docsTocButton = document.getElementById('docs-toc-toggle');
  const docsSidebar = document.getElementById('docs-sidebar');
  docsTocButton?.addEventListener('click', () => {
    const open = docsSidebar.classList.toggle('open');
    docsTocButton.setAttribute('aria-expanded', String(open));
  });
  const tocLinks = [...document.querySelectorAll('.docs-toc a')];
  if (tocLinks.length && 'IntersectionObserver' in window) {
    const visibleSections = new Map();
    const spy = new IntersectionObserver((entries) => {
      entries.forEach((entry) => visibleSections.set(entry.target.id, entry.isIntersecting));
      const current = [...visibleSections.entries()].find(([, visible]) => visible)?.[0];
      if (current) tocLinks.forEach((link) => link.classList.toggle('active', link.getAttribute('href') === `#${current}`));
    }, { rootMargin: '-90px 0px -65% 0px' });
    document.querySelectorAll('.doc-section[id]').forEach((section) => spy.observe(section));
  }

  applyLanguage(initialLanguage());
  renderCommand();
  renderLanguage('zh-CN');
})();
