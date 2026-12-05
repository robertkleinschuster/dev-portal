#import "PTCatalogScreen.h"
#import "PTCatalogScreen+Cards.h"
#import "PTAppScreen.h"
#import "PTState.h"
#import "PTInstaller.h"
#import "PTNotifications.h"
#import "PTBackground.h"
#import "PTAppCell.h"
#import "PTCardCell.h"
#import "PTStatusView.h"
#import "PTEmptyView.h"
#import "PTFormat.h"
#import "PTTheme.h"

static NSString *const kApp = @"app", *const kCard = @"card";

typedef NS_ENUM(NSInteger, PTSection) { PTSectionCards, PTSectionUpdates, PTSectionApps };

@implementation PTCatalogScreen {
    PTStatusView *_status;
    PTEmptyView *_empty;
    NSArray *_sections;    // NSArray of @[@(PTSection), rows]
    NSString *_pendingOpen;
}

- (instancetype)init {
    if ((self = [super initWithStyle:UITableViewStyleInsetGrouped])) {
        self.title = @"Apps";
        self.navigationItem.largeTitleDisplayMode = UINavigationItemLargeTitleDisplayModeAlways;
    }
    return self;
}

- (void)viewDidLoad {
    [super viewDidLoad];
    UITableView *t = self.tableView;
    t.cellLayoutMarginsFollowReadableWidth = YES;   // iPad: a readable column, not a stretched list
    t.estimatedRowHeight = 84;
    t.rowHeight = UITableViewAutomaticDimension;
    [t registerClass:PTAppCell.class forCellReuseIdentifier:kApp];
    [t registerClass:PTCardCell.class forCellReuseIdentifier:kCard];
    _status = [[PTStatusView alloc] initWithFrame:CGRectMake(0, 0, t.bounds.size.width, 32)];
    t.tableHeaderView = _status;
    _empty = [PTEmptyView new];
    __weak PTCatalogScreen *me = self;
    _empty.onButton = ^{ [PTState.shared refresh]; [me reload]; };
    self.refreshControl = [UIRefreshControl new];
    [self.refreshControl addTarget:self action:@selector(pulled) forControlEvents:UIControlEventValueChanged];
    NSNotificationCenter *nc = NSNotificationCenter.defaultCenter;
    for (NSString *n in @[PTStateChanged, PTInstallerChanged, PTNotificationsChanged])
        [nc addObserver:self selector:@selector(reload) name:n object:nil];
    [nc addObserver:self selector:@selector(reload) name:UIContentSizeCategoryDidChangeNotification object:nil];
    [self reload];
}

- (void)viewDidLayoutSubviews {
    [super viewDidLayoutSubviews];
    // the header's height follows its text (text size, width)
    CGSize fit = [_status systemLayoutSizeFittingSize:CGSizeMake(self.tableView.bounds.size.width, UILayoutFittingCompressedSize.height)
                        withHorizontalFittingPriority:UILayoutPriorityRequired verticalFittingPriority:UILayoutPriorityFittingSizeLevel];
    if (fabs(fit.height - _status.frame.size.height) > 0.5) {
        _status.frame = CGRectMake(0, 0, self.tableView.bounds.size.width, fit.height);
        self.tableView.tableHeaderView = _status;
    }
}

- (void)pulled {
    [PTState.shared refresh];
    if (!PTState.shared.loading) [self.refreshControl endRefreshing];
}

#pragma mark What is shown

- (void)reload {
    PTState *s = PTState.shared;
    PTCatalog *c = s.catalog;
    if (!s.loading && self.refreshControl.refreshing) [self.refreshControl endRefreshing];
    [self showStatus];
    NSMutableArray *sections = [NSMutableArray array];
    NSArray *cards = [self cards];
    if (cards.count) [sections addObject:@[@(PTSectionCards), cards]];
    BOOL refused = s.link == PTLinkRefused;
    if (c && !refused) {
        NSArray *updates = c.updatesForThisDevice;
        NSMutableArray *rest = [c.apps mutableCopy];
        [rest removeObjectsInArray:updates];
        if (updates.count) [sections addObject:@[@(PTSectionUpdates), updates]];
        if (rest.count) [sections addObject:@[@(PTSectionApps), rest]];
        self.navigationController.tabBarItem.badgeValue = updates.count ? [NSString stringWithFormat:@"%lu", (unsigned long)updates.count] : nil;
        if (s.link == PTLinkLive) [PTBackground setBadge:(NSInteger)updates.count];
    }
    _sections = sections;
    [self showEmpty];
    [self.tableView reloadData];
    if (_pendingOpen && c) {
        NSString *b = _pendingOpen;
        _pendingOpen = nil;
        [self openApp:b animated:NO];
    }
    if (c.apps.count && s.link == PTLinkLive) [PTNotifications.shared refresh];
}

- (void)showStatus {
    PTState *s = PTState.shared;
    NSString *ago = PTAgoText(s.catalogAt);
    switch (s.link) {
        case PTLinkOff: [_status showSymbol:nil text:@"" tint:UIColor.secondaryLabelColor busy:NO]; return;
        case PTLinkUnknown:
        case PTLinkLive:
            if (s.loading) [_status showSymbol:nil text:@"Wird aktualisiert …" tint:UIColor.secondaryLabelColor busy:YES];
            else [_status showSymbol:nil text:s.catalogAt ? [@"Aktualisiert " stringByAppendingString:ago] : @"" tint:UIColor.secondaryLabelColor busy:NO];
            return;
        case PTLinkOffline:
            [_status showSymbol:@"wifi.slash" text:s.catalog ? [NSString stringWithFormat:@"Portal nicht erreichbar – Stand %@", ago] : @"Portal nicht erreichbar"
                           tint:UIColor.secondaryLabelColor busy:s.loading];
            return;
        case PTLinkNotReady:
            [_status showSymbol:@"hourglass" text:@"Das Portal prüft den Zugang …" tint:UIColor.secondaryLabelColor busy:YES];
            return;
        case PTLinkRefused:
            [_status showSymbol:@"hand.raised.fill" text:@"Kein Zugang" tint:PTTheme.alarm busy:NO];
            return;
        case PTLinkUnexpected:
            [_status showSymbol:@"exclamationmark.triangle" text:s.catalog ? [NSString stringWithFormat:@"Unerwartete Antwort des Portals – Stand %@", ago]
                                                                           : @"Unerwartete Antwort des Portals"
                           tint:UIColor.secondaryLabelColor busy:s.loading];
            return;
    }
}

- (void)showEmpty {
    PTState *s = PTState.shared;
    BOOL hasApps = NO;
    for (NSArray *sec in _sections) if ([sec[0] integerValue] != PTSectionCards) hasApps = YES;
    if (hasApps) { self.tableView.backgroundView = nil; return; }
    self.tableView.backgroundView = _empty;
    switch (s.link) {
        case PTLinkOff:
            [_empty showSymbol:@"antenna.radiowaves.left.and.right.slash" title:@"Kein Portal eingerichtet"
                          text:@"Diese Version wurde ohne Portal-Adresse gebaut. Auf dem Mac mit dem Portal neu bauen." button:nil busy:NO];
            break;
        case PTLinkRefused:
            [_empty showSymbol:@"hand.raised" title:@"Kein Zugang" text:s.refusal button:@"Erneut versuchen" busy:NO];
            break;
        case PTLinkOffline:
            [_empty showSymbol:@"wifi.slash" title:@"Portal nicht erreichbar"
                          text:@"Ist Tailscale auf diesem Gerät verbunden? Das Portal wird automatisch erneut gefragt." button:@"Erneut versuchen" busy:s.loading];
            break;
        case PTLinkUnexpected:
            [_empty showSymbol:@"exclamationmark.triangle" title:@"Unerwartete Antwort"
                          text:@"Das Portal kennt diese Abfrage vielleicht noch nicht. Es wird automatisch erneut gefragt." button:@"Erneut versuchen" busy:s.loading];
            break;
        case PTLinkNotReady:
            [_empty showSymbol:@"hourglass" title:@"Zugang wird geprüft" text:@"Das Portal erkennt dieses Gerät gleich." button:nil busy:YES];
            break;
        case PTLinkUnknown:
            [_empty showSymbol:@"shippingbox" title:@"Apps werden geladen" text:nil button:nil busy:YES];
            break;
        case PTLinkLive:
            [_empty showSymbol:@"shippingbox" title:@"Noch keine Apps"
                          text:@"Auf dem Mac veröffentlicht „devportal publish“ eine App – sie erscheint dann hier." button:nil busy:NO];
            break;
    }
}

#pragma mark Table

- (NSInteger)numberOfSectionsInTableView:(UITableView *)tableView { return (NSInteger)_sections.count; }

- (NSInteger)tableView:(UITableView *)tableView numberOfRowsInSection:(NSInteger)section {
    return (NSInteger)[_sections[(NSUInteger)section][1] count];
}

- (PTSection)kind:(NSInteger)section { return (PTSection)[_sections[(NSUInteger)section][0] integerValue]; }

- (id)itemAt:(NSIndexPath *)ip { return _sections[(NSUInteger)ip.section][1][(NSUInteger)ip.row]; }

- (UITableViewCell *)tableView:(UITableView *)tableView cellForRowAtIndexPath:(NSIndexPath *)ip {
    if ([self kind:ip.section] == PTSectionCards) {
        PTCardCell *cell = [tableView dequeueReusableCellWithIdentifier:kCard forIndexPath:ip];
        [self fillCard:cell with:[self itemAt:ip]];
        return cell;
    }
    PTApp *app = [self itemAt:ip];
    PTAppCell *cell = [tableView dequeueReusableCellWithIdentifier:kApp forIndexPath:ip];
    [cell showApp:app in:PTState.shared.catalog];
    [cell.action removeTarget:nil action:NULL forControlEvents:UIControlEventAllEvents];
    [cell.action addTarget:self action:@selector(actionTapped:) forControlEvents:UIControlEventTouchUpInside];
    cell.action.tag = ip.section * 10000 + ip.row;
    return cell;
}

- (void)actionTapped:(UIButton *)b {
    NSIndexPath *ip = [NSIndexPath indexPathForRow:b.tag % 10000 inSection:b.tag / 10000];
    if ((NSUInteger)ip.section >= _sections.count || [self kind:ip.section] == PTSectionCards) return;
    if ((NSUInteger)ip.row >= [_sections[(NSUInteger)ip.section][1] count]) return;
    [PTInstaller.shared install:[self itemAt:ip]];
}

- (NSString *)tableView:(UITableView *)tableView titleForHeaderInSection:(NSInteger)section {
    switch ([self kind:section]) {
        case PTSectionCards: return nil;
        case PTSectionUpdates: return @"Updates für dieses Gerät";
        case PTSectionApps: return [self kind:0] == PTSectionUpdates || (_sections.count > 1 && [self kind:1] == PTSectionUpdates) ? @"Weitere Apps" : @"Alle Apps";
    }
    return nil;
}

- (UIView *)tableView:(UITableView *)tableView viewForHeaderInSection:(NSInteger)section {
    if ([self kind:section] != PTSectionUpdates) return nil;
    return [self updatesHeader:[_sections[(NSUInteger)section][1] count]];
}

- (NSString *)tableView:(UITableView *)tableView titleForFooterInSection:(NSInteger)section {
    if ([self kind:section] != PTSectionApps || PTState.shared.catalog.device) return nil;
    return @"Welche Version auf welchem Gerät läuft, melden die Apps selbst, sobald sie nach Updates fragen.";
}

- (BOOL)tableView:(UITableView *)tableView shouldHighlightRowAtIndexPath:(NSIndexPath *)ip {
    return [self kind:ip.section] != PTSectionCards;
}

- (void)tableView:(UITableView *)tableView didSelectRowAtIndexPath:(NSIndexPath *)ip {
    if ([self kind:ip.section] == PTSectionCards) return;
    PTApp *app = [self itemAt:ip];
    [self.navigationController pushViewController:[[PTAppScreen alloc] initWithBundle:app.current.bundle] animated:YES];
}

- (void)openApp:(NSString *)bundle animated:(BOOL)animated {
    if (![PTState.shared.catalog appWithBundle:bundle]) { _pendingOpen = bundle; return; }   // once the catalog is there
    [self.navigationController popToRootViewControllerAnimated:NO];
    [self.navigationController pushViewController:[[PTAppScreen alloc] initWithBundle:bundle] animated:animated];
}

@end
