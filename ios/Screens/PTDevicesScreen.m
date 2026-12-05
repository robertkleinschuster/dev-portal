#import "PTDevicesScreen.h"
#import "PTState.h"
#import "PTFormat.h"
#import "PTTheme.h"

typedef NS_ENUM(NSInteger, PTDevSection) { PTDevProfile, PTDevInProfile, PTDevReported };

static const NSInteger kWarnDays = 30;

@implementation PTDevicesScreen {
    NSArray *_sections;    // NSNumber (PTDevSection)
    NSArray *_profileRows; // @[title, value, NSNumber alarm]
}

- (instancetype)init {
    if ((self = [super initWithStyle:UITableViewStyleInsetGrouped])) {
        self.title = @"Geräte";
        self.navigationItem.largeTitleDisplayMode = UINavigationItemLargeTitleDisplayModeAlways;
    }
    return self;
}

- (void)viewDidLoad {
    [super viewDidLoad];
    self.tableView.cellLayoutMarginsFollowReadableWidth = YES;
    self.tableView.rowHeight = UITableViewAutomaticDimension;
    self.tableView.estimatedRowHeight = 60;
    self.refreshControl = [UIRefreshControl new];
    [self.refreshControl addTarget:self action:@selector(pulled) forControlEvents:UIControlEventValueChanged];
    [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(reload) name:PTStateChanged object:nil];
    [self reload];
}

- (void)pulled {
    [PTState.shared refresh];
    if (!PTState.shared.loading) [self.refreshControl endRefreshing];
}

- (void)reload {
    PTState *s = PTState.shared;
    if (!s.loading && self.refreshControl.refreshing) [self.refreshControl endRefreshing];
    PTProfile *p = s.profile;
    NSMutableArray *rows = [NSMutableArray array];
    if (p.expires) {
        BOOL soon = PTDaysLeft(p.expires) < kWarnDays;
        [rows addObject:@[@"Profil gültig bis", [NSString stringWithFormat:@"%@\n%@", PTDateText(p.expires), PTDaysLeftText(p.expires)], @(soon)]];
    }
    if (p.certExpires) {
        BOOL soon = PTDaysLeft(p.certExpires) < kWarnDays;
        [rows addObject:@[@"Zertifikat gültig bis", [NSString stringWithFormat:@"%@\n%@", PTDateText(p.certExpires), PTDaysLeftText(p.certExpires)], @(soon)]];
    }
    if (p.updated) [rows addObject:@[@"Geräteliste von Apple", [@"geladen " stringByAppendingString:PTAgoText(p.updated)], @NO]];
    if (!p) [rows addObject:@[@"Profil", s.link == PTLinkLive || s.loading ? @"wird geladen …" : @"nicht bekannt", @NO]];
    _profileRows = rows;
    NSMutableArray *sections = [NSMutableArray arrayWithObject:@(PTDevProfile)];
    if (p.devices.count) [sections addObject:@(PTDevInProfile)];
    if (s.catalog.devices.count) [sections addObject:@(PTDevReported)];
    _sections = sections;
    [self.tableView reloadData];
}

- (PTDevSection)kind:(NSInteger)section { return (PTDevSection)[_sections[(NSUInteger)section] integerValue]; }

- (NSInteger)numberOfSectionsInTableView:(UITableView *)tableView { return (NSInteger)_sections.count; }

- (NSInteger)tableView:(UITableView *)tableView numberOfRowsInSection:(NSInteger)section {
    switch ([self kind:section]) {
        case PTDevProfile: return (NSInteger)_profileRows.count;
        case PTDevInProfile: return (NSInteger)PTState.shared.profile.devices.count;
        case PTDevReported: return (NSInteger)PTState.shared.catalog.devices.count;
    }
    return 0;
}

- (NSString *)tableView:(UITableView *)tableView titleForHeaderInSection:(NSInteger)section {
    switch ([self kind:section]) {
        case PTDevProfile: return @"Entwicklungsprofil";
        case PTDevInProfile: return [NSString stringWithFormat:@"Im Profil (%lu)", (unsigned long)PTState.shared.profile.devices.count];
        case PTDevReported: return @"Gemeldete Versionen";
    }
    return nil;
}

- (NSString *)tableView:(UITableView *)tableView titleForFooterInSection:(NSInteger)section {
    switch ([self kind:section]) {
        case PTDevProfile: return @"Danach starten die Apps nicht mehr. Ein neues Profil kommt mit neuen Versionen der Apps.";
        case PTDevInProfile:
            return @"Nur diese Geräte können die Apps installieren. Neues Gerät: auf ihm in Safari „apps/“ öffnen und „Gerät anmelden“ tippen – "
                   @"danach die Apps neu veröffentlichen.";
        case PTDevReported: return @"Nach den Namen in Tailscale. Die Apps melden ihre Version, wenn sie nach Updates fragen.";
    }
    return nil;
}

- (UITableViewCell *)tableView:(UITableView *)tableView cellForRowAtIndexPath:(NSIndexPath *)ip {
    UITableViewCell *cell = [[UITableViewCell alloc] initWithStyle:UITableViewCellStyleDefault reuseIdentifier:nil];
    cell.selectionStyle = UITableViewCellSelectionStyleNone;
    UIListContentConfiguration *c;
    switch ([self kind:ip.section]) {
        case PTDevProfile: {
            NSArray *r = _profileRows[(NSUInteger)ip.row];
            c = [UIListContentConfiguration valueCellConfiguration];
            c.text = r[0];
            c.secondaryText = r[1];
            if ([r[2] boolValue]) c.secondaryTextProperties.color = PTTheme.alarm;
            break;
        }
        case PTDevInProfile: c = [self profileDevice:PTState.shared.profile.devices[(NSUInteger)ip.row]]; break;
        case PTDevReported: return [self reportedCell:PTState.shared.catalog.devices[(NSUInteger)ip.row]];
    }
    cell.contentConfiguration = c;
    return cell;
}

- (UIListContentConfiguration *)profileDevice:(PTProfileDevice *)d {
    UIListContentConfiguration *c = [UIListContentConfiguration subtitleCellConfiguration];
    c.image = [UIImage systemImageNamed:d.pad ? @"ipad" : @"iphone"];
    c.imageProperties.tintColor = UIColor.secondaryLabelColor;
    c.text = d.name;
    PTCatalog *cat = PTState.shared.catalog;
    NSMutableArray *missing = [NSMutableArray array];
    for (PTApp *a in cat.apps)
        if (![d.apps containsObject:a.current.bundle]) [missing addObject:a.current.name];
    NSString *model = d.model.length ? d.model : (d.pad ? @"iPad" : @"iPhone");
    if (d.tailnet) model = [model stringByAppendingFormat:@" · %@", d.tailnet];
    NSString *apps = missing.count ? [@"Fehlt in: " stringByAppendingString:[missing componentsJoinedByString:@", "]]
                                   : (cat.apps.count ? @"In allen Apps enthalten" : @"");
    c.secondaryText = apps.length ? [NSString stringWithFormat:@"%@\n%@", model, apps] : model;
    c.secondaryTextProperties.color = missing.count ? PTTheme.behind : UIColor.secondaryLabelColor;
    return c;
}

- (UITableViewCell *)reportedCell:(PTDevice *)d {
    UITableViewCell *cell = [[UITableViewCell alloc] initWithStyle:UITableViewCellStyleDefault reuseIdentifier:nil];
    cell.selectionStyle = UITableViewCellSelectionStyleNone;
    PTCatalog *cat = PTState.shared.catalog;
    NSUInteger current = 0, behind = 0;
    for (PTApp *a in cat.apps) {
        switch ([a stateOn:d.ID]) {
            case PTInstallCurrent: current++; break;
            case PTInstallBehind: behind++; break;
            case PTInstallUnknown: break;
        }
    }
    UIListContentConfiguration *c = [UIListContentConfiguration subtitleCellConfiguration];
    c.image = [UIImage systemImageNamed:PTDeviceSymbol(d.kind)];
    c.imageProperties.tintColor = UIColor.secondaryLabelColor;
    c.text = [d.ID isEqualToString:cat.device] ? [d.name stringByAppendingString:@" · dieses Gerät"] : d.name;
    NSString *apps = current + behind == 1 ? @"1 App" : [NSString stringWithFormat:@"%lu Apps", (unsigned long)(current + behind)];
    c.secondaryText = [NSString stringWithFormat:@"%@ · zuletzt %@", apps, PTAgoText(d.seen)];
    c.secondaryTextProperties.color = UIColor.secondaryLabelColor;
    cell.contentConfiguration = c;
    UILabel *badge = [PTTheme label:UIFontTextStyleSubheadline weight:UIFontWeightSemibold color:behind ? PTTheme.behind : PTTheme.good];
    badge.text = behind ? [NSString stringWithFormat:@"%lu veraltet", (unsigned long)behind] : @"Aktuell";
    badge.translatesAutoresizingMaskIntoConstraints = YES;
    [badge sizeToFit];
    cell.accessoryView = badge;
    return cell;
}

@end
