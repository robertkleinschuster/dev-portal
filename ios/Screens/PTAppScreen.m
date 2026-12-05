#import "PTAppScreen.h"
#import "PTAppHeader.h"
#import "PTState.h"
#import "PTInstaller.h"
#import "PTFormat.h"
#import "PTTheme.h"

typedef NS_ENUM(NSInteger, PTRows) { PTRowsNotes, PTRowsDevices, PTRowsInfo, PTRowsPrevious, PTRowsLinks };

@implementation PTAppScreen {
    NSString *_bundle;
    PTApp *_app;
    PTAppHeader *_header;
    NSArray *_sections;   // NSNumber (PTRows)
    NSArray *_info;       // @[title, value]
}

- (instancetype)initWithBundle:(NSString *)bundle {
    if ((self = [super initWithStyle:UITableViewStyleInsetGrouped])) {
        _bundle = [bundle copy];
        self.navigationItem.largeTitleDisplayMode = UINavigationItemLargeTitleDisplayModeNever;
    }
    return self;
}

- (void)viewDidLoad {
    [super viewDidLoad];
    self.tableView.cellLayoutMarginsFollowReadableWidth = YES;
    self.tableView.rowHeight = UITableViewAutomaticDimension;
    self.tableView.estimatedRowHeight = 52;
    _header = [PTAppHeader new];
    [_header.action addTarget:self action:@selector(install) forControlEvents:UIControlEventTouchUpInside];
    [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(reload) name:PTStateChanged object:nil];
    [self reload];
}

- (void)viewDidLayoutSubviews {
    [super viewDidLayoutSubviews];
    CGFloat w = self.tableView.bounds.size.width;
    CGSize fit = [_header systemLayoutSizeFittingSize:CGSizeMake(w, UILayoutFittingCompressedSize.height)
                        withHorizontalFittingPriority:UILayoutPriorityRequired verticalFittingPriority:UILayoutPriorityFittingSizeLevel];
    if (fabs(fit.height - _header.frame.size.height) > 0.5 || fabs(w - _header.frame.size.width) > 0.5) {
        _header.frame = CGRectMake(0, 0, w, fit.height);
        self.tableView.tableHeaderView = _header;
    }
}

- (void)reload {
    PTCatalog *c = PTState.shared.catalog;
    _app = [c appWithBundle:_bundle];
    if (!_app) {
        self.title = nil;
        self.tableView.tableHeaderView = nil;
        _sections = @[];
        UILabel *gone = [PTTheme label:UIFontTextStyleBody weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
        gone.text = @"Diese App ist nicht mehr im Portal veröffentlicht.";
        gone.textAlignment = NSTextAlignmentCenter;
        self.tableView.backgroundView = gone;
        [self.tableView reloadData];
        return;
    }
    self.tableView.backgroundView = nil;
    self.title = _app.current.name;
    [_header showApp:_app in:c];
    self.tableView.tableHeaderView = _header;
    [self.view setNeedsLayout];
    NSMutableArray *sections = [NSMutableArray array];
    if (_app.current.notes.length) [sections addObject:@(PTRowsNotes)];
    [sections addObject:@(PTRowsDevices)];
    [sections addObject:@(PTRowsInfo)];
    if (_app.previous) [sections addObject:@(PTRowsPrevious)];
    if (_app.current.page) [sections addObject:@(PTRowsLinks)];
    _sections = sections;
    NSMutableArray *info = [NSMutableArray array];
    [info addObject:@[@"Veröffentlicht", PTDateText(_app.published)]];
    if (_app.size > 0) [info addObject:@[@"Größe", PTSizeText(_app.size)]];
    if (PTFamiliesText(_app).length) [info addObject:@[@"Für", PTFamiliesText(_app)]];
    if (_app.minOS) [info addObject:@[@"Benötigt", [@"iOS " stringByAppendingString:_app.minOS]]];
    if (_app.profileExpires)
        [info addObject:@[@"Läuft bis", [NSString stringWithFormat:@"%@ (%@)", PTDateText(_app.profileExpires), PTDaysLeftText(_app.profileExpires)]]];
    [info addObject:@[@"Bundle-ID", _app.current.bundle]];
    _info = info;
    [self.tableView reloadData];
}

- (void)install {
    if (_app) [PTInstaller.shared install:_app];
}

#pragma mark Table

- (PTRows)rows:(NSInteger)section { return (PTRows)[_sections[(NSUInteger)section] integerValue]; }

- (NSInteger)numberOfSectionsInTableView:(UITableView *)tableView { return (NSInteger)_sections.count; }

- (NSInteger)tableView:(UITableView *)tableView numberOfRowsInSection:(NSInteger)section {
    switch ([self rows:section]) {
        case PTRowsNotes: return 1;
        case PTRowsDevices: return (NSInteger)MAX(1u, [self reported].count);
        case PTRowsInfo: return (NSInteger)_info.count;
        case PTRowsPrevious: return 2;
        case PTRowsLinks: return 1;
    }
    return 0;
}

- (NSString *)tableView:(UITableView *)tableView titleForHeaderInSection:(NSInteger)section {
    switch ([self rows:section]) {
        case PTRowsNotes: return @"Neu in dieser Version";
        case PTRowsDevices: return @"Auf deinen Geräten";
        case PTRowsInfo: return @"Informationen";
        case PTRowsPrevious: return @"Vorherige Version";
        case PTRowsLinks: return nil;
    }
    return nil;
}

- (NSString *)tableView:(UITableView *)tableView titleForFooterInSection:(NSInteger)section {
    switch ([self rows:section]) {
        case PTRowsDevices: return @"Die Apps melden ihre Version, wenn sie nach Updates fragen.";
        case PTRowsPrevious: return @"Installiert die Version davor über die aktuelle – zum Beispiel, wenn die neue einen Fehler hat. Die Daten der App bleiben.";
        default: return nil;
    }
}

// the reporting devices that the catalog names, this device first
- (NSArray *)reported {
    PTCatalog *c = PTState.shared.catalog;
    NSMutableArray *out = [NSMutableArray array];
    for (PTInstall *i in _app.installs) {
        if (![c deviceWithID:i.device]) continue;
        if ([i.device isEqualToString:c.device]) [out insertObject:i atIndex:0];
        else [out addObject:i];
    }
    return out;
}

- (UITableViewCell *)plainCell {
    UITableViewCell *cell = [[UITableViewCell alloc] initWithStyle:UITableViewCellStyleDefault reuseIdentifier:nil];
    cell.selectionStyle = UITableViewCellSelectionStyleNone;
    return cell;
}

- (UITableViewCell *)tableView:(UITableView *)tableView cellForRowAtIndexPath:(NSIndexPath *)ip {
    UITableViewCell *cell = [self plainCell];
    UIListContentConfiguration *c;
    switch ([self rows:ip.section]) {
        case PTRowsNotes:
            c = [UIListContentConfiguration cellConfiguration];
            c.text = _app.current.notes;
            break;
        case PTRowsDevices: return [self deviceCell:ip.row];
        case PTRowsInfo:
            c = [UIListContentConfiguration valueCellConfiguration];
            c.text = _info[(NSUInteger)ip.row][0];
            c.secondaryText = _info[(NSUInteger)ip.row][1];
            c.prefersSideBySideTextAndSecondaryText = YES;
            break;
        case PTRowsPrevious:
            if (ip.row == 0) {
                c = [UIListContentConfiguration subtitleCellConfiguration];
                PTPrevious *p = _app.previous;
                c.text = [@"Version " stringByAppendingString:PTVersionText(p.version, p.build)];
                c.secondaryText = p.notes.length ? [NSString stringWithFormat:@"%@\n%@", PTDateText(p.published), p.notes] : PTDateText(p.published);
                c.secondaryTextProperties.color = UIColor.secondaryLabelColor;
            } else {
                c = [UIListContentConfiguration cellConfiguration];
                c.text = @"Diese Version installieren";
                c.textProperties.color = PTTheme.accent;
                cell.selectionStyle = UITableViewCellSelectionStyleDefault;
            }
            break;
        case PTRowsLinks:
            c = [UIListContentConfiguration cellConfiguration];
            c.text = @"Im Browser öffnen";
            c.image = [UIImage systemImageNamed:@"safari"];
            c.textProperties.color = PTTheme.accent;
            cell.selectionStyle = UITableViewCellSelectionStyleDefault;
            break;
    }
    cell.contentConfiguration = c;
    return cell;
}

- (UITableViewCell *)deviceCell:(NSInteger)row {
    UITableViewCell *cell = [self plainCell];
    UIListContentConfiguration *c = [UIListContentConfiguration subtitleCellConfiguration];
    NSArray *reported = [self reported];
    PTCatalog *cat = PTState.shared.catalog;
    if (!reported.count) {
        c = [UIListContentConfiguration cellConfiguration];
        c.text = @"Noch kein Gerät hat diese App gemeldet.";
        c.textProperties.color = UIColor.secondaryLabelColor;
        cell.contentConfiguration = c;
        return cell;
    }
    PTInstall *i = reported[(NSUInteger)row];
    PTDevice *d = [cat deviceWithID:i.device];
    BOOL here = [i.device isEqualToString:cat.device];
    BOOL current = [_app stateOn:i.device] == PTInstallCurrent;
    c.image = [UIImage systemImageNamed:PTDeviceSymbol(d.kind)];
    c.imageProperties.tintColor = UIColor.secondaryLabelColor;
    c.text = here ? [d.name stringByAppendingString:@" · dieses Gerät"] : d.name;
    c.secondaryText = [NSString stringWithFormat:@"Build %@ · gemeldet %@", i.build, PTAgoText(i.at)];
    c.secondaryTextProperties.color = UIColor.secondaryLabelColor;
    cell.contentConfiguration = c;
    UILabel *badge = [PTTheme label:UIFontTextStyleSubheadline weight:UIFontWeightSemibold color:current ? PTTheme.good : PTTheme.behind];
    badge.text = current ? @"Aktuell" : @"Veraltet";
    badge.translatesAutoresizingMaskIntoConstraints = YES;
    [badge sizeToFit];
    cell.accessoryView = badge;
    return cell;
}

- (BOOL)tableView:(UITableView *)tableView shouldHighlightRowAtIndexPath:(NSIndexPath *)ip {
    PTRows r = [self rows:ip.section];
    return r == PTRowsLinks || (r == PTRowsPrevious && ip.row == 1);
}

- (void)tableView:(UITableView *)tableView didSelectRowAtIndexPath:(NSIndexPath *)ip {
    [tableView deselectRowAtIndexPath:ip animated:YES];
    PTRows r = [self rows:ip.section];
    if (r == PTRowsLinks) [UIApplication.sharedApplication openURL:_app.current.page options:@{} completionHandler:nil];
    else if (r == PTRowsPrevious && ip.row == 1) [self confirmPrevious:[tableView cellForRowAtIndexPath:ip]];
}

- (void)confirmPrevious:(UIView *)source {
    PTPrevious *p = _app.previous;
    PTApp *app = _app;
    UIAlertController *a = [UIAlertController alertControllerWithTitle:[NSString stringWithFormat:@"Version %@ installieren?", PTVersionText(p.version, p.build)]
        message:[NSString stringWithFormat:@"%@ wird durch die Version davor ersetzt. Die Daten der App bleiben.", app.current.name]
        preferredStyle:UIAlertControllerStyleActionSheet];
    [a addAction:[UIAlertAction actionWithTitle:@"Installieren" style:UIAlertActionStyleDefault handler:^(UIAlertAction *x) {
        [PTInstaller.shared installPrevious:app];
    }]];
    [a addAction:[UIAlertAction actionWithTitle:@"Abbrechen" style:UIAlertActionStyleCancel handler:nil]];
    a.popoverPresentationController.sourceView = source;
    a.popoverPresentationController.sourceRect = source.bounds;
    [self presentViewController:a animated:YES completion:nil];
}

@end
