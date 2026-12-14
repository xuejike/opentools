const { execSync } = require('child_process');
const fs = require('fs');
const path = require('path');

const distDir = 'D:\\project\\mygo\\opentools\\plugins-market\\dist';
const npmDir = path.join(distDir, 'npm-packages');

const plugins = [
    { dir: 'marketplace', id: 'com.opentools.marketplace', name: 'marketplace', version: '1.0.1', desc: 'openTools 插件市场' },
    { dir: 'calcpad', id: 'com.opentools.calcpad', name: 'calcpad', version: '1.0.0', desc: '逐行计算稿纸' },
    { dir: 'clipboard', id: 'com.opentools.clipboard', name: 'clipboard', version: '1.2.0', desc: '超级剪贴板' },
    { dir: 'jsontool', id: 'com.opentools.jsontool', name: 'jsontool', version: '1.0.0', desc: 'JSON 工具' },
    { dir: 'lifecycle-demo', id: 'com.opentools.plugindemo', name: 'plugindemo', version: '1.0.0', desc: '插件功能演示' },
    { dir: 'scheduler', id: 'com.opentools.scheduler', name: 'scheduler', version: '0.1.0', desc: '定时任务中心' },
];

console.log('==> 开始发布插件到 npm\n');

for (const p of plugins) {
    const otpFile = path.join(distDir, `${p.id}-${p.version}.otp`);
    const pkgDir = path.join(npmDir, p.name);
    
    console.log(`\n==> 准备发布: ${p.name} v${p.version}`);
    
    // 创建包目录
    fs.mkdirSync(pkgDir, { recursive: true });
    
    // 复制 .otp 文件
    if (fs.existsSync(otpFile)) {
        fs.copyFileSync(otpFile, path.join(pkgDir, 'plugin.otp'));
    } else {
        console.log(`  ✗ 找不到 ${otpFile}`);
        continue;
    }
    
    // 创建 package.json
    const packageJson = {
        name: `opentools-${p.name}`,
        version: p.version,
        description: p.desc,
        files: ['plugin.otp'],
        publishConfig: { access: 'public' },
        repository: {
            type: 'git',
            url: 'https://github.com/xuejike/opentools-marketplace'
        },
        keywords: ['opentools', 'plugin'],
        author: 'openTools Team',
        license: 'MIT'
    };
    
    fs.writeFileSync(path.join(pkgDir, 'package.json'), JSON.stringify(packageJson, null, 2));
    console.log(`  ✓ 包目录已创建: ${pkgDir}`);
    
    // 发布
    console.log('  发布到 npm...');
    try {
        const result = execSync('npm publish --registry https://registry.npmjs.org --access public', { 
            cwd: pkgDir, 
            encoding: 'utf-8',
            stdio: ['pipe', 'pipe', 'pipe']
        });
        console.log(`  ✓ 发布成功`);
        console.log(`    ${result.trim()}`);
    } catch (e) {
        if (e.stdout && e.stdout.includes('cannot publish over')) {
            console.log(`  ⚠ 版本已存在，跳过`);
        } else {
            console.log(`  ✗ 发布失败: ${e.stderr || e.message}`);
        }
    }
}

console.log('\n==> 发布完成');
