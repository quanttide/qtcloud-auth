// 品牌标识：圆角方块 + 用户轮廓，与 favicon.svg 同形
function BrandMark({ size = 32 }: { size?: number }) {
  return (
    <svg
      className="brandMark"
      width={size}
      height={size}
      viewBox="0 0 32 32"
      role="img"
      aria-label="量潮账号"
    >
      <rect width="32" height="32" rx="9" fill="#4f46e5" />
      <circle cx="16" cy="12.5" r="4.2" fill="none" stroke="#fff" strokeWidth="2" />
      <path
        d="M8 25c1.3-4.6 4.6-7 8-7s6.7 2.4 8 7"
        fill="none"
        stroke="#fff"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  )
}

export default BrandMark
