/* 贪吃蛇游戏 - 主逻辑
 * 使用 HTML5 Canvas 渲染，方向键 / WASD 控制，R 键重启。
 */
(function () {
  'use strict';

  const canvas   = document.getElementById('game-canvas');
  const ctx      = canvas.getContext('2d');
  const scoreEl  = document.getElementById('score');
  const highEl   = document.getElementById('high-score');
  const restartBtn = document.getElementById('restart-btn');

  // 网格配置
  const GRID = 20;                       // 20×20 格子
  const CELL = canvas.width / GRID;      // 每格像素
  const TICK_MS = 120;                   // 每帧间隔 (ms)

  // 方向向量
  const DIR = {
    UP:    { x:  0, y: -1 },
    DOWN:  { x:  0, y:  1 },
    LEFT:  { x: -1, y:  0 },
    RIGHT: { x:  1, y:  0 },
  };

  let snake, direction, nextDirection, food, score, highScore, alive, timer;

  // 初始化 / 重启
  function init() {
    snake = [
      { x: 10, y: 10 },
      { x:  9, y: 10 },
      { x:  8, y: 10 },
    ];
    direction = DIR.RIGHT;
    nextDirection = DIR.RIGHT;
    score = 0;
    alive = true;
    placeFood();
    updateScore();
    restartBtn.style.display = 'none';

    if (timer) clearInterval(timer);
    timer = setInterval(tick, TICK_MS);
  }

  // 随机放置食物（避开蛇身）
  function placeFood() {
    while (true) {
      const f = {
        x: Math.floor(Math.random() * GRID),
        y: Math.floor(Math.random() * GRID),
      };
      if (!snake.some(s => s.x === f.x && s.y === f.y)) {
        food = f;
        return;
      }
    }
  }

  function updateScore() {
    scoreEl.textContent = score;
    highScore = Math.max(highScore || 0, score);
    highEl.textContent = highScore;
  }

  function gameOver() {
    alive = false;
    clearInterval(timer);
    timer = null;
    restartBtn.style.display = 'inline-block';

    // 半透明遮罩 + 提示
    ctx.fillStyle = 'rgba(0, 0, 0, 0.6)';
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.fillStyle = '#fff';
    ctx.font = 'bold 32px sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText('游戏结束', canvas.width / 2, canvas.height / 2 - 10);
    ctx.font = '16px sans-serif';
    ctx.fillText('按 R 或点击按钮重新开始', canvas.width / 2, canvas.height / 2 + 20);
  }

  // 主循环：更新状态
  function tick() {
    direction = nextDirection;
    const head = {
      x: snake[0].x + direction.x,
      y: snake[0].y + direction.y,
    };

    // 撞墙
    if (head.x < 0 || head.x >= GRID || head.y < 0 || head.y >= GRID) {
      draw();
      return gameOver();
    }
    // 撞自身
    if (snake.some(s => s.x === head.x && s.y === head.y)) {
      draw();
      return gameOver();
    }

    snake.unshift(head);

    // 吃到食物
    if (head.x === food.x && head.y === food.y) {
      score += 1;
      updateScore();
      placeFood();
    } else {
      snake.pop();
    }

    draw();
  }

  // 渲染
  function draw() {
    // 背景
    ctx.fillStyle = '#0d1b2a';
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    // 网格线（淡）
    ctx.strokeStyle = 'rgba(255,255,255,0.04)';
    ctx.lineWidth = 1;
    for (let i = 1; i < GRID; i++) {
      ctx.beginPath();
      ctx.moveTo(i * CELL, 0);
      ctx.lineTo(i * CELL, canvas.height);
      ctx.stroke();
      ctx.beginPath();
      ctx.moveTo(0, i * CELL);
      ctx.lineTo(canvas.width, i * CELL);
      ctx.stroke();
    }

    // 食物
    ctx.fillStyle = '#ff5252';
    ctx.beginPath();
    ctx.arc(
      food.x * CELL + CELL / 2,
      food.y * CELL + CELL / 2,
      CELL / 2 - 2, 0, Math.PI * 2
    );
    ctx.fill();

    // 蛇
    snake.forEach((seg, i) => {
      ctx.fillStyle = i === 0 ? '#81c784' : '#4caf50';
      ctx.fillRect(seg.x * CELL + 1, seg.y * CELL + 1, CELL - 2, CELL - 2);
    });
  }

  // 键盘控制（防止 180° 反向）
  function isOpposite(a, b) {
    return a.x === -b.x && a.y === -b.y;
  }

  document.addEventListener('keydown', function (e) {
    const k = e.key.toLowerCase();
    let nd = null;
    if (k === 'arrowup'    || k === 'w') nd = DIR.UP;
    else if (k === 'arrowdown'  || k === 's') nd = DIR.DOWN;
    else if (k === 'arrowleft'  || k === 'a') nd = DIR.LEFT;
    else if (k === 'arrowright' || k === 'd') nd = DIR.RIGHT;
    else if (k === 'r') { init(); return; }

    if (nd && !isOpposite(nd, direction)) {
      nextDirection = nd;
      e.preventDefault();
    }
  });

  restartBtn.addEventListener('click', init);

  // 启动
  init();
})();
