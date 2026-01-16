// ==================== 全局状态 ====================
let sortArray = [];
let sorting = false;
let comparisons = 0;
let swaps = 0;

// ==================== 工具函数 ====================
function sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
}

function showDemo(demoId) {
    // 隐藏所有demo
    document.querySelectorAll('.demo-section').forEach(el => {
        el.classList.remove('active');
    });
    
    // 显示选中的demo
    const demo = document.getElementById(demoId + '-demo');
    if (demo) {
        demo.classList.add('active');
        demo.scrollIntoView({ behavior: 'smooth', block: 'start' });
        
        // 初始化对应的demo
        if (demoId === 'quicksort') {
            initQuickSort();
        } else if (demoId === 'binarysearch') {
            initBinarySearch();
        } else if (demoId === 'astar') {
            initAstar();
        } else if (demoId === 'knapsack') {
            initKnapsack();
        }
    }
}

function closeDemo() {
    document.querySelectorAll('.demo-section').forEach(el => {
        el.classList.remove('active');
    });
}

// ==================== 快速排序 ====================

function initQuickSort() {
    sortArray = generateRandomArray(30);
    renderBars();
    resetStats();
}

function generateRandomArray(size) {
    const arr = [];
    for (let i = 0; i < size; i++) {
        arr.push(Math.floor(Math.random() * 90) + 10);
    }
    return arr;
}

function updateSortSize(value) {
    document.getElementById('sortSizeValue').textContent = value;
}

function generateNewData() {
    const size = parseInt(document.getElementById('sortSize').value);
    sortArray = generateRandomArray(size);
    renderBars();
    resetStats();
}

function resetStats() {
    comparisons = 0;
    swaps = 0;
    document.getElementById('comparisons').textContent = '0';
    document.getElementById('swaps').textContent = '0';
    document.getElementById('sortTime').textContent = '0ms';
}

function renderBars() {
    const container = document.getElementById('barsContainer');
    container.innerHTML = '';
    
    const maxVal = Math.max(...sortArray);
    sortArray.forEach((val, idx) => {
        const bar = document.createElement('div');
        bar.className = 'bar';
        bar.style.height = (val / maxVal * 250) + 'px';
        bar.style.width = Math.max(600 / sortArray.length - 4, 10) + 'px';
        bar.id = 'bar-' + idx;
        container.appendChild(bar);
    });
}

async function startQuickSort() {
    if (sorting) return;
    sorting = true;
    
    resetStats();
    const startTime = performance.now();
    
    await quickSort(0, sortArray.length - 1);
    
    const endTime = performance.now();
    document.getElementById('sortTime').textContent = (endTime - startTime).toFixed(2) + 'ms';
    
    // 标记所有为已排序
    document.querySelectorAll('.bar').forEach(bar => {
        bar.classList.add('sorted');
    });
    
    sorting = false;
}

async function quickSort(left, right) {
    if (left >= right) return;
    
    const pivotIndex = await partition(left, right);
    await quickSort(left, pivotIndex - 1);
    await quickSort(pivotIndex + 1, right);
}

async function partition(left, right) {
    const pivot = sortArray[right];
    let i = left - 1;
    
    for (let j = left; j < right; j++) {
        comparisons++;
        document.getElementById('comparisons').textContent = comparisons;
        
        // 高亮正在比较的元素
        const barJ = document.getElementById('bar-' + j);
        const barRight = document.getElementById('bar-' + right);
        barJ.classList.add('comparing');
        barRight.classList.add('comparing');
        
        await sleep(50);
        
        if (sortArray[j] < pivot) {
            i++;
            if (i !== j) {
                // 交换
                [sortArray[i], sortArray[j]] = [sortArray[j], sortArray[i]];
                swaps++;
                document.getElementById('swaps').textContent = swaps;
                renderBars();
                await sleep(50);
            }
        }
        
        barJ.classList.remove('comparing');
        barRight.classList.remove('comparing');
    }
    
    // 将基准值放到正确位置
    [sortArray[i + 1], sortArray[right]] = [sortArray[right], sortArray[i + 1]];
    swaps++;
    document.getElementById('swaps').textContent = swaps;
    renderBars();
    
    return i + 1;
}

function compareAlgorithms() {
    const size = sortArray.length;
    
    // 快速排序：O(n log n)
    const quickSortOps = size * Math.log2(size);
    
    // 冒泡排序：O(n²)
    const bubbleSortOps = size * size;
    
    const speedup = (bubbleSortOps / quickSortOps).toFixed(1);
    
    alert(`性能对比（${size}个数据）：
    
🐢 冒泡排序：约 ${bubbleSortOps.toFixed(0)} 次操作
⚡ 快速排序：约 ${quickSortOps.toFixed(0)} 次操作

提速：${speedup}倍！

实际场景：
• 淘宝100万商品排序
  - 冒泡：需要1小时
  - 快速：只要0.5秒`);
}

// ==================== 二分查找 ====================

let searchArray = [];

function initBinarySearch() {
    // 生成已排序的数组
    searchArray = Array.from({length: 100}, (_, i) => i + 1);
    renderSearchBars();
    document.getElementById('searchSteps').textContent = '0';
    document.getElementById('searchResult').textContent = '-';
    document.getElementById('speedup').textContent = '-';
}

function renderSearchBars() {
    const container = document.getElementById('searchBarsContainer');
    container.innerHTML = '';
    
    searchArray.forEach((val, idx) => {
        const bar = document.createElement('div');
        bar.className = 'bar';
        bar.style.height = (val / Math.max(...searchArray) * 250) + 'px';
        bar.style.width = Math.max(600 / searchArray.length - 2, 5) + 'px';
        bar.id = 'search-bar-' + idx;
        container.appendChild(bar);
    });
}

async function startBinarySearch() {
    const target = parseInt(document.getElementById('searchTarget').value);
    
    // 重置
    document.querySelectorAll('#searchBarsContainer .bar').forEach(bar => {
        bar.classList.remove('comparing', 'sorted');
    });
    
    let steps = 0;
    let left = 0;
    let right = searchArray.length - 1;
    let found = false;
    
    while (left <= right) {
        steps++;
        const mid = Math.floor((left + right) / 2);
        
        // 高亮搜索范围
        for (let i = left; i <= right; i++) {
            document.getElementById('search-bar-' + i).classList.add('comparing');
        }
        
        await sleep(500);
        
        // 移除高亮
        for (let i = left; i <= right; i++) {
            document.getElementById('search-bar-' + i).classList.remove('comparing');
        }
        
        // 高亮中间元素
        const midBar = document.getElementById('search-bar-' + mid);
        midBar.classList.add('sorted');
        
        document.getElementById('searchSteps').textContent = steps;
        
        if (searchArray[mid] === target) {
            found = true;
            document.getElementById('searchResult').textContent = `找到了！位置${mid}`;
            break;
        } else if (searchArray[mid] < target) {
            left = mid + 1;
        } else {
            right = mid - 1;
        }
        
        await sleep(300);
        midBar.classList.remove('sorted');
    }
    
    if (!found) {
        document.getElementById('searchResult').textContent = '未找到';
    }
}

function compareSearch() {
    const size = searchArray.length;
    const binarySteps = Math.ceil(Math.log2(size));
    const linearSteps = size / 2; // 平均
    
    const speedup = (linearSteps / binarySteps).toFixed(1);
    document.getElementById('speedup').textContent = speedup + 'x';
    
    alert(`查找对比（${size}个数据）：

🐢 线性查找：平均 ${linearSteps} 次
⚡ 二分查找：最多 ${binarySteps} 次

提速：${speedup}倍！

实际场景：
• 12306查车次（10万数据）
  - 线性：50000次
  - 二分：17次
• 速度差2941倍！`);
}

// ==================== A*寻路 ====================

let grid = [];
let startNode = {x: 2, y: 2};
let endNode = {x: 17, y: 12};
const gridWidth = 20;
const gridHeight = 15;
const cellSize = 30;

function initAstar() {
    const canvas = document.getElementById('gridCanvas');
    const ctx = canvas.getContext('2d');
    
    // 初始化网格
    grid = Array(gridHeight).fill().map(() => Array(gridWidth).fill(0));
    
    // 添加一些障碍物
    for (let i = 0; i < 30; i++) {
        const x = Math.floor(Math.random() * gridWidth);
        const y = Math.floor(Math.random() * gridHeight);
        if ((x !== startNode.x || y !== startNode.y) && 
            (x !== endNode.x || y !== endNode.y)) {
            grid[y][x] = 1;
        }
    }
    
    drawGrid();
    
    // 添加点击事件
    canvas.onclick = (e) => {
        const rect = canvas.getBoundingClientRect();
        const x = Math.floor((e.clientX - rect.left) / cellSize);
        const y = Math.floor((e.clientY - rect.top) / cellSize);
        
        if (x >= 0 && x < gridWidth && y >= 0 && y < gridHeight) {
            grid[y][x] = grid[y][x] === 1 ? 0 : 1;
            drawGrid();
        }
    };
}

function drawGrid() {
    const canvas = document.getElementById('gridCanvas');
    const ctx = canvas.getContext('2d');
    
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    
    // 绘制网格
    for (let y = 0; y < gridHeight; y++) {
        for (let x = 0; x < gridWidth; x++) {
            if (grid[y][x] === 1) {
                // 障碍物
                ctx.fillStyle = '#475569';
            } else {
                ctx.fillStyle = 'rgba(30, 41, 59, 0.5)';
            }
            
            ctx.fillRect(x * cellSize, y * cellSize, cellSize - 2, cellSize - 2);
        }
    }
    
    // 绘制起点
    ctx.fillStyle = '#10b981';
    ctx.fillRect(startNode.x * cellSize, startNode.y * cellSize, cellSize - 2, cellSize - 2);
    ctx.fillText('起', startNode.x * cellSize + 8, startNode.y * cellSize + 20);
    
    // 绘制终点
    ctx.fillStyle = '#ef4444';
    ctx.fillRect(endNode.x * cellSize, endNode.y * cellSize, cellSize - 2, cellSize - 2);
    ctx.fillText('终', endNode.x * cellSize + 8, endNode.y * cellSize + 20);
}

async function startAstar() {
    const startTime = performance.now();
    
    // A*算法实现（简化版）
    const openSet = [{...startNode, g: 0, h: manhattanDistance(startNode, endNode), f: 0}];
    const closedSet = new Set();
    const cameFrom = new Map();
    
    let explored = 0;
    
    while (openSet.length > 0) {
        // 找到f值最小的节点
        openSet.sort((a, b) => a.f - b.f);
        const current = openSet.shift();
        
        if (current.x === endNode.x && current.y === endNode.y) {
            // 找到路径
            const path = reconstructPath(cameFrom, current);
            await drawPath(path);
            
            const endTime = performance.now();
            document.getElementById('exploredNodes').textContent = explored;
            document.getElementById('pathLength').textContent = path.length;
            document.getElementById('astarTime').textContent = (endTime - startTime).toFixed(2) + 'ms';
            return;
        }
        
        closedSet.add(`${current.x},${current.y}`);
        explored++;
        document.getElementById('exploredNodes').textContent = explored;
        
        // 可视化探索过程
        const canvas = document.getElementById('gridCanvas');
        const ctx = canvas.getContext('2d');
        ctx.fillStyle = 'rgba(99, 102, 241, 0.3)';
        ctx.fillRect(current.x * cellSize, current.y * cellSize, cellSize - 2, cellSize - 2);
        
        await sleep(20);
        
        // 检查邻居
        const neighbors = getNeighbors(current);
        for (const neighbor of neighbors) {
            const key = `${neighbor.x},${neighbor.y}`;
            if (closedSet.has(key)) continue;
            
            const g = current.g + 1;
            const h = manhattanDistance(neighbor, endNode);
            const f = g + h;
            
            const existingNode = openSet.find(n => n.x === neighbor.x && n.y === neighbor.y);
            if (!existingNode) {
                openSet.push({...neighbor, g, h, f});
                cameFrom.set(key, current);
            } else if (g < existingNode.g) {
                existingNode.g = g;
                existingNode.f = f;
                cameFrom.set(key, current);
            }
        }
    }
    
    alert('找不到路径！尝试移除一些障碍物。');
}

function manhattanDistance(a, b) {
    return Math.abs(a.x - b.x) + Math.abs(a.y - b.y);
}

function getNeighbors(node) {
    const neighbors = [];
    const dirs = [{x:0,y:-1}, {x:1,y:0}, {x:0,y:1}, {x:-1,y:0}];
    
    for (const dir of dirs) {
        const nx = node.x + dir.x;
        const ny = node.y + dir.y;
        
        if (nx >= 0 && nx < gridWidth && ny >= 0 && ny < gridHeight && grid[ny][nx] === 0) {
            neighbors.push({x: nx, y: ny});
        }
    }
    
    return neighbors;
}

function reconstructPath(cameFrom, current) {
    const path = [current];
    let key = `${current.x},${current.y}`;
    
    while (cameFrom.has(key)) {
        current = cameFrom.get(key);
        path.unshift(current);
        key = `${current.x},${current.y}`;
    }
    
    return path;
}

async function drawPath(path) {
    const canvas = document.getElementById('gridCanvas');
    const ctx = canvas.getContext('2d');
    
    for (const node of path) {
        ctx.fillStyle = '#fbbf24';
        ctx.fillRect(node.x * cellSize + 5, node.y * cellSize + 5, cellSize - 12, cellSize - 12);
        await sleep(50);
    }
}

function addObstacles() {
    for (let i = 0; i < 20; i++) {
        const x = Math.floor(Math.random() * gridWidth);
        const y = Math.floor(Math.random() * gridHeight);
        if ((x !== startNode.x || y !== startNode.y) && 
            (x !== endNode.x || y !== endNode.y)) {
            grid[y][x] = 1;
        }
    }
    drawGrid();
}

function clearGrid() {
    grid = Array(gridHeight).fill().map(() => Array(gridWidth).fill(0));
    drawGrid();
}

// ==================== 背包问题 ====================

let items = [];
let budget = 500;

function initKnapsack() {
    items = [
        {name: 'iPhone 15', price: 300, value: 400},
        {name: 'AirPods', price: 150, value: 180},
        {name: 'iPad', price: 400, value: 450},
        {name: 'Watch', price: 200, value: 220},
        {name: 'MacBook', price: 800, value: 900},
        {name: '充电宝', price: 80, value: 100},
        {name: '数据线', price: 30, value: 35},
        {name: '保护壳', price: 50, value: 60},
        {name: '钢化膜', price: 20, value: 25},
        {name: '键盘', price: 300, value: 320},
    ];
    
    renderItems();
    document.getElementById('totalItems').textContent = items.length;
}

function updateBudget(value) {
    budget = parseInt(value);
    document.getElementById('budgetValue').textContent = value;
}

function randomizeItems() {
    items.forEach(item => {
        item.price = Math.floor(Math.random() * 400) + 50;
        item.value = item.price + Math.floor(Math.random() * 200);
    });
    renderItems();
}

function renderItems() {
    const container = document.getElementById('itemsList');
    container.innerHTML = '';
    
    items.forEach((item, idx) => {
        const card = document.createElement('div');
        card.style.cssText = `
            background: rgba(15, 23, 42, 0.6);
            border: 1px solid rgba(255, 255, 255, 0.1);
            border-radius: 8px;
            padding: 16px;
        `;
        card.innerHTML = `
            <div style="font-weight: 600; margin-bottom: 8px;">${item.name}</div>
            <div style="color: #94a3b8; font-size: 0.9em;">价格: ¥${item.price}</div>
            <div style="color: #10b981; font-size: 0.9em;">价值: ¥${item.value}</div>
            <div style="color: #64748b; font-size: 0.85em; margin-top: 4px;">
                性价比: ${(item.value / item.price).toFixed(2)}
            </div>
        `;
        container.appendChild(card);
    });
}

function solveKnapsack() {
    const n = items.length;
    const W = budget;
    
    // 动态规划表：dp[i][w] = 前i个物品，容量w下的最大价值
    const dp = Array(n + 1).fill().map(() => Array(W + 1).fill(0));
    
    let calculations = 0;
    
    // 填表
    for (let i = 1; i <= n; i++) {
        for (let w = 0; w <= W; w++) {
            calculations++;
            
            if (items[i-1].price <= w) {
                // 可以放入：选择放或不放，取最大值
                dp[i][w] = Math.max(
                    dp[i-1][w],  // 不放
                    dp[i-1][w - items[i-1].price] + items[i-1].value  // 放
                );
            } else {
                // 放不下
                dp[i][w] = dp[i-1][w];
            }
        }
    }
    
    // 回溯找出选中的物品
    const selected = [];
    let w = W;
    for (let i = n; i > 0; i--) {
        if (dp[i][w] !== dp[i-1][w]) {
            selected.push(items[i-1]);
            w -= items[i-1].price;
        }
    }
    
    // 显示结果
    const solutionDiv = document.getElementById('solution');
    solutionDiv.innerHTML = '';
    
    let totalPrice = 0;
    let totalValue = 0;
    
    if (selected.length === 0) {
        solutionDiv.innerHTML = '<p style="color: #94a3b8;">预算太少，买不了任何商品</p>';
    } else {
        selected.forEach(item => {
            totalPrice += item.price;
            totalValue += item.value;
            
            const itemDiv = document.createElement('div');
            itemDiv.style.cssText = `
                display: inline-block;
                background: rgba(16, 185, 129, 0.2);
                border: 1px solid #10b981;
                border-radius: 8px;
                padding: 12px 16px;
                margin: 8px;
            `;
            itemDiv.innerHTML = `
                ✅ ${item.name} (¥${item.price}, 价值¥${item.value})
            `;
            solutionDiv.appendChild(itemDiv);
        });
        
        const summary = document.createElement('div');
        summary.style.cssText = 'margin-top: 20px; padding-top: 20px; border-top: 1px solid rgba(255, 255, 255, 0.1);';
        summary.innerHTML = `
            <p>💰 总花费: ¥${totalPrice} / ¥${budget}</p>
            <p>💎 总价值: ¥${totalValue}</p>
            <p>📈 性价比: ${(totalValue / totalPrice).toFixed(2)}</p>
        `;
        solutionDiv.appendChild(summary);
    }
    
    document.getElementById('selectedItems').textContent = selected.length;
    document.getElementById('totalValue').textContent = totalValue;
    document.getElementById('dpCalculations').textContent = calculations;
}

// ==================== 初始化 ====================
document.addEventListener('DOMContentLoaded', () => {
    console.log('算法可视化平台已加载');
});
