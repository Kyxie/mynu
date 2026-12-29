export const languages = { en: 'English', 'zh-CN': '简体中文' }
export type Locale = keyof typeof languages
export type ErrorMessage = 'connectionFailed' | 'dishInUse' | 'menuUpdateFailed' | 'photoOpenFailed'

const preference = 'mynu.locale'

export function initialLocale(): Locale {
  try {
    const saved = localStorage.getItem(preference)
    if (saved === 'en' || saved === 'zh-CN') return saved
  } catch {
    // Storage can be unavailable in private browsing.
  }
  for (const language of navigator.languages) {
    const base = language.toLowerCase().split('-')[0]
    if (base === 'en') return 'en'
    if (base === 'zh') return 'zh-CN'
  }
  return 'en'
}

export function saveLocale(locale: Locale) {
  try {
    localStorage.setItem(preference, locale)
  } catch {
    // The language can still change for the current session.
  }
}

const en = {
  mainNavigation: 'Main navigation',
  myMenu: 'My menu',
  calendar: 'Calendar',
  sortDishes: 'Sort dishes',
  name: 'Name',
  newestFirst: 'Newest first',
  today: 'Today',
  monthView: 'Month view',
  previousMonth: 'Previous month',
  nextMonth: 'Next month',
  collapseCalendar: 'Collapse calendar',
  mealsRecorded: 'Meals recorded',
  slots: { breakfast: 'Breakfast', lunch: 'Lunch', dinner: 'Dinner', snack: 'Snack' },
  addToSlot: (slot: string) => `Add to ${slot.toLowerCase()}`,
  removeFromSlot: (dish: string, slot: string) => `Remove ${dish} from ${slot.toLowerCase()}`,
  camera: 'Camera',
  photoLibrary: 'Photo library',
  firstDish: 'Add your first dish',
  takePhoto: 'Take a photo',
  importPhotos: 'Import from Photos',
  allPhotos: 'All Photos',
  choosePhotos: 'Choose photos',
  addDish: 'Add dish',
  addDishes: 'Add dishes',
  newDish: 'New dish',
  saveDishes: 'Save dishes',
  dishName: 'Dish name',
  numberedDishName: (number: number) => `Dish name ${number}`,
  discardPhoto: 'Discard photo',
  editDish: 'Edit dish',
  deleteDish: 'Delete dish',
  deleteDishQuestion: 'Delete dish?',
  cancelDeletion: 'Cancel deletion',
  confirmDeletion: 'Confirm deletion',
  saveDish: 'Save dish',
  working: 'Working…',
  menuUnavailable: 'Menu unavailable',
  connectionFailed: 'Connection failed. Try again.',
  dishInUse: 'This dish is still on the calendar.',
  menuUpdateFailed: 'Could not update menu. Try again.',
  photoOpenFailed: 'Could not open photo. Choose a JPEG, PNG or WebP image.',
  settings: 'Settings',
  back: 'Back',
  user: 'User',
  menuStats: (dishes: number) => `1 menu · ${dishes} ${dishes === 1 ? 'dish' : 'dishes'}`,
  manageMenu: 'Manage menu',
  joinSharedMenu: 'Join a shared menu',
  summary: 'Summary',
  language: 'Language',
  notifications: 'Notifications',
  enableNotifications: 'Enable notifications',
  notificationsBlocked: 'Allow notifications in your device or browser settings.',
  notificationsUnavailable: 'Notifications are unavailable here.',
  notificationPermissionFailed: 'Could not request notification permission. Try again.',
  personalization: 'Personalization',
  appearance: 'Appearance',
  themes: {
    system: 'System',
    cream: 'Cream',
    brown: 'Brown',
    monochrome: 'Black & white',
    white: 'White',
    black: 'Black',
  },
  weekStartsOn: 'Week starts on',
  monday: 'Mon',
  sunday: 'Sun',
  backupRestore: 'Backup and restore',
}

export const messages: Record<Locale, typeof en> = {
  en,
  'zh-CN': {
    mainNavigation: '主导航',
    myMenu: '我的菜单',
    calendar: '日历',
    sortDishes: '菜品排序',
    name: '名称',
    newestFirst: '最新添加',
    today: '今天',
    monthView: '月视图',
    previousMonth: '上个月',
    nextMonth: '下个月',
    collapseCalendar: '收起日历',
    mealsRecorded: '已安排餐食',
    slots: { breakfast: '早餐', lunch: '午餐', dinner: '晚餐', snack: '加餐' },
    addToSlot: (slot) => `给${slot}加菜`,
    removeFromSlot: (dish, slot) => `从${slot}移除${dish}`,
    camera: '相机',
    photoLibrary: '照片图库',
    firstDish: '添加第一道菜',
    takePhoto: '拍照',
    importPhotos: '从相册导入',
    allPhotos: '所有照片',
    choosePhotos: '选择照片',
    addDish: '添加菜品',
    addDishes: '添加菜品',
    newDish: '新建菜品',
    saveDishes: '保存菜品',
    dishName: '菜名',
    numberedDishName: (number) => `第 ${number} 道菜的菜名`,
    discardPhoto: '移除照片',
    editDish: '编辑菜品',
    deleteDish: '删除菜品',
    deleteDishQuestion: '删除这道菜？',
    cancelDeletion: '取消删除',
    confirmDeletion: '确认删除',
    saveDish: '保存菜品',
    working: '处理中…',
    menuUnavailable: '无法加载菜单',
    connectionFailed: '连接失败，请重试。',
    dishInUse: '这道菜仍在日历中。',
    menuUpdateFailed: '无法更新菜单，请重试。',
    photoOpenFailed: '无法打开照片，请选择 JPEG、PNG 或 WebP 图片。',
    settings: '设置',
    back: '返回',
    user: '用户',
    menuStats: (dishes) => `1 个菜单 · ${dishes} 道菜`,
    manageMenu: '管理菜单',
    joinSharedMenu: '加入共享菜单',
    summary: '总结',
    language: '语言',
    notifications: '通知',
    enableNotifications: '开启通知',
    notificationsBlocked: '请在系统或浏览器设置中允许通知。',
    notificationsUnavailable: '当前环境无法使用通知。',
    notificationPermissionFailed: '无法请求通知权限，请重试。',
    personalization: '个性化',
    appearance: '外观',
    themes: {
      system: '跟随系统',
      cream: '米色',
      brown: '棕色',
      monochrome: '黑白色',
      white: '白色',
      black: '黑色',
    },
    weekStartsOn: '每周开始于',
    monday: '周一',
    sunday: '周日',
    backupRestore: '备份与恢复',
  },
}
